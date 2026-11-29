package main

import (
	"errors"
	"image"
	"io/fs"
	"log/slog"
	"math"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestRunBatchUsesConfigSeedsInOutputNames(t *testing.T) {
	dir := t.TempDir()
	first := writeBatchConfig(t, dir, "energy.v2.json", `{"width":40,"height":24,"seed":42}`)
	second := writeBatchConfig(t, dir, "focus.conf", `{"width":40,"height":24,"seed":100}`)
	args := cli.BatchArgs{
		ConfigPaths: []string{first, second},
		Count:       2,
		OutputDir:   filepath.Join(dir, "nested", "results"),
	}

	if err := runBatch(args, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("runBatch(): %v", err)
	}

	want := []string{"energy.v2-42.png", "energy.v2-43.png", "focus-100.png", "focus-101.png"}
	if got := batchOutputNames(t, args.OutputDir); !slices.Equal(got, want) {
		t.Errorf("batch outputs = %v, want %v", got, want)
	}
}

func TestRunBatchAppliesOverridesAndIgnoresJSONOutput(t *testing.T) {
	dir := t.TempDir()
	first := writeBatchConfig(t, dir, "energy.json", `{"width":80,"height":24,"seed":42,"output":""}`)
	second := writeBatchConfig(t, dir, "focus.json", `{"width":90,"height":32,"seed":100,"output":"image.jpg"}`)
	args := cli.BatchArgs{
		ConfigPaths: []string{first, second},
		Count:       1,
		OutputDir:   filepath.Join(dir, "results"),
		Overrides:   config.Overrides{Width: new(40), Seed: new(uint64(7))},
	}

	if err := runBatch(args, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("runBatch(): %v", err)
	}

	for _, tt := range []struct {
		file string
		size image.Point
	}{
		{"energy-7.png", image.Pt(40, 24)},
		{"focus-7.png", image.Pt(40, 32)},
	} {
		img := decodeTestPNG(t, filepath.Join(args.OutputDir, tt.file))
		if got := img.Bounds().Size(); got != tt.size {
			t.Errorf("%s size = %v, want %v", tt.file, got, tt.size)
		}
	}
}

func TestRunBatchRejectsInvalidArguments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "results")
	tests := []struct {
		name  string
		count int
		dir   string
		want  string
	}{
		{"zero count", 0, dir, "count must be positive"},
		{"negative count", -1, dir, "count must be positive"},
		{"empty output directory", 1, "", "output directory is empty"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := cli.BatchArgs{Count: tt.count, OutputDir: tt.dir}

			err := runBatch(args, slog.New(slog.DiscardHandler))

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("runBatch() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRunBatchRejectsOverflowBeforeGeneratingSequence(t *testing.T) {
	args := cli.BatchArgs{
		Count:     2,
		OutputDir: filepath.Join(t.TempDir(), "results"),
		Overrides: config.Overrides{Width: new(40), Height: new(24), Seed: new(uint64(math.MaxUint64))},
	}

	err := runBatch(args, slog.New(slog.DiscardHandler))

	if err == nil || !strings.Contains(err.Error(), "seed range overflows") {
		t.Errorf("runBatch(): %v, want seed overflow", err)
	}

	if got := batchOutputNames(t, args.OutputDir); len(got) != 0 {
		t.Errorf("batch outputs = %v, want none", got)
	}
}

func TestRunBatchAcceptsLastUint64Seed(t *testing.T) {
	args := cli.BatchArgs{
		Count:     2,
		OutputDir: filepath.Join(t.TempDir(), "results"),
		Overrides: config.Overrides{Width: new(40), Height: new(24), Seed: new(uint64(math.MaxUint64 - 1))},
	}

	if err := runBatch(args, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("runBatch(): %v", err)
	}

	want := []string{"cover-18446744073709551614.png", "cover-18446744073709551615.png"}
	if got := batchOutputNames(t, args.OutputDir); !slices.Equal(got, want) {
		t.Errorf("batch outputs = %v, want %v", got, want)
	}
}

func TestRunBatchKeepsOutputsBeforeError(t *testing.T) {
	dir := t.TempDir()
	first := writeBatchConfig(t, dir, "first.json", `{"width":40,"height":24,"seed":42}`)
	last := writeBatchConfig(t, dir, "last.json", `{"width":40,"height":24,"seed":100}`)

	tests := []struct {
		name     string
		contents string
		want     string
	}{
		{"invalid JSON", `{"width":`, "decode config"},
		{"render error", `{"width":0}`, "dimensions must be positive"},
		{"seed overflow", `{"width":40,"height":24,"seed":18446744073709551615}`, "seed range overflows"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			broken := writeBatchConfig(t, dir, "broken.json", tt.contents)
			args := cli.BatchArgs{ConfigPaths: []string{first, broken, last}, Count: 2, OutputDir: filepath.Join(dir, "results")}

			err := runBatch(args, slog.New(slog.DiscardHandler))

			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), strconv.Quote(broken)) {
				t.Errorf("runBatch() error = %v, want %q for %s", err, tt.want, broken)
			}

			want := []string{"first-42.png", "first-43.png"}
			if got := batchOutputNames(t, args.OutputDir); !slices.Equal(got, want) {
				t.Errorf("batch outputs = %v, want %v", got, want)
			}
		})
	}
}

func TestRunBatchStopsAtExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cover-6.png")
	const original = "keep these bytes"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatalf("write existing output: %v", err)
	}
	args := cli.BatchArgs{Count: 3, OutputDir: dir, Overrides: config.Overrides{Width: new(40), Height: new(24)}}

	err := runBatch(args, slog.New(slog.DiscardHandler))

	if !errors.Is(err, fs.ErrExist) || !strings.Contains(err.Error(), "create PNG") {
		t.Errorf("runBatch() error = %v, want collision during PNG creation", err)
	}
	data, err := os.ReadFile(path) // #nosec G304 -- Reads the existing output under t.TempDir.
	if err != nil || string(data) != original {
		t.Errorf("existing output = %q, err = %v, want %q", data, err, original)
	}

	want := []string{"cover-5.png", "cover-6.png"}
	if got := batchOutputNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("batch outputs = %v, want %v", got, want)
	}
}

func TestRunBatchStopsAtCollisionBetweenConfigurations(t *testing.T) {
	dir := t.TempDir()
	first := writeBatchConfig(t, dir, "cover.json", `{"width":40,"height":24,"seed":42}`)
	second := writeBatchConfig(t, dir, "cover.conf", `{"width":80,"height":32,"seed":42}`)
	later := writeBatchConfig(t, dir, "later.json", `{"width":40,"height":24}`)
	args := cli.BatchArgs{
		ConfigPaths: []string{first, second, later},
		Count:       1,
		OutputDir:   filepath.Join(dir, "results"),
	}

	err := runBatch(args, slog.New(slog.DiscardHandler))

	if !errors.Is(err, fs.ErrExist) || !strings.Contains(err.Error(), strconv.Quote(second)) {
		t.Errorf("runBatch(): %v, want a collision for %q", err, second)
	}

	want := []string{"cover-42.png"}
	if got := batchOutputNames(t, args.OutputDir); !slices.Equal(got, want) {
		t.Errorf("batch outputs = %v, want %v", got, want)
	}

	img := decodeTestPNG(t, filepath.Join(args.OutputDir, "cover-42.png"))
	if got, want := img.Bounds().Size(), image.Pt(40, 24); got != want {
		t.Errorf("surviving PNG size = %v, want %v from the first configuration", got, want)
	}
}

func TestRunBatchCannotCreateOutputDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("create file at output directory path: %v", err)
	}
	args := cli.BatchArgs{Count: 1, OutputDir: path}

	err := runBatch(args, slog.New(slog.DiscardHandler))

	pathErr, ok := errors.AsType[*fs.PathError](err)
	if !ok || pathErr.Path != path {
		t.Errorf("runBatch() error = %v, want a wrapped path error for %q", err, path)
	}
}

func TestRunBatchUsesSeedForRendering(t *testing.T) {
	dir := t.TempDir()
	path := writeBatchConfig(t, dir, "energy.json", `{"width":40,"height":24,"iterations":5000,"seed":42}`)
	batch := cli.BatchArgs{ConfigPaths: []string{path}, Count: 2, OutputDir: filepath.Join(dir, "results")}
	single := cli.GenerateArgs{
		ConfigPath: path,
		Overrides:  config.Overrides{Seed: new(uint64(43)), Output: new(filepath.Join(dir, "single.png"))},
	}
	logger := slog.New(slog.DiscardHandler)

	if err := runBatch(batch, logger); err != nil {
		t.Fatalf("runBatch(): %v", err)
	}
	if err := runGenerate(single, logger); err != nil {
		t.Fatalf("runGenerate(): %v", err)
	}

	first := decodeTestPNG(t, filepath.Join(batch.OutputDir, "energy-42.png"))
	second := decodeTestPNG(t, filepath.Join(batch.OutputDir, "energy-43.png"))
	want := decodeTestPNG(t, filepath.Join(dir, "single.png"))
	if !samePixels(second, want) || samePixels(second, first) {
		t.Error("batch PNG for seed 43 must match single generation and differ from batch seed 42")
	}
}

func batchOutputNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read batch output directory: %v", err)
	}

	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name()
	}

	return names
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}

	bounds := a.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb, ba := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb || aa != ba {
				return false
			}
		}
	}

	return true
}

func writeBatchConfig(t *testing.T, dir, name, contents string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write configuration %q: %v", path, err)
	}

	return path
}
