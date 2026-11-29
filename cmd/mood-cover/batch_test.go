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
	"reflect"
	"strings"
	"testing"
)

func TestRunBatchWithJSON(t *testing.T) {
	dir := t.TempDir()
	first := writeBatchConfig(t, dir, "energy.v2.json", `{"width":80,"height":24,"seed":42,"output":""}`)
	second := writeBatchConfig(t, dir, "focus.conf", `{"width":90,"height":32,"seed":100,"output":""}`)

	tests := []struct {
		name  string
		seed  *uint64
		files []string
	}{
		{"per config seed", nil, []string{"energy.v2-42.png", "energy.v2-43.png", "focus-100.png", "focus-101.png"}},
		{"common seed", new(uint64(7)), []string{"energy.v2-7.png", "energy.v2-8.png", "focus-7.png", "focus-8.png"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := cli.BatchArgs{
				ConfigPaths: []string{first, second},
				Count:       2,
				OutputDir:   filepath.Join(t.TempDir(), "results"),
				Overrides:   config.Overrides{Width: new(40), Seed: tt.seed},
			}

			if err := runBatch(args, slog.New(slog.DiscardHandler)); err != nil {
				t.Fatalf("runBatch(): %v", err)
			}

			entries, err := os.ReadDir(args.OutputDir)
			if err != nil || len(entries) != len(tt.files) {
				t.Fatalf("batch output = %v, err = %v, want %v", entries, err, tt.files)
			}
			for i, name := range tt.files {
				if entries[i].Name() != name {
					t.Errorf("output %d = %q, want %q", i, entries[i].Name(), name)
				}
			}

			firstPNG := decodeTestPNG(t, filepath.Join(args.OutputDir, tt.files[0]))
			secondPNG := decodeTestPNG(t, filepath.Join(args.OutputDir, tt.files[2]))
			if got, want := firstPNG.Bounds().Size(), image.Pt(40, 24); got != want {
				t.Errorf("first configuration size = %v, want %v", got, want)
			}
			if got, want := secondPNG.Bounds().Size(), image.Pt(40, 32); got != want {
				t.Errorf("second configuration size = %v, want %v", got, want)
			}
		})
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
			if _, err := os.Stat(dir); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("output directory after invalid arguments: %v, want fs.ErrNotExist", err)
			}
		})
	}
}

func TestRunBatchSeedLimit(t *testing.T) {
	args := cli.BatchArgs{
		Count:     2,
		OutputDir: filepath.Join(t.TempDir(), "results"),
		Overrides: config.Overrides{Width: new(40), Height: new(24), Seed: new(uint64(math.MaxUint64))},
	}
	logger := slog.New(slog.DiscardHandler)

	err := runBatch(args, logger)

	if err == nil || !strings.Contains(err.Error(), "seed range overflows uint64") {
		t.Fatalf("runBatch() with count 2: %v, want seed overflow", err)
	}
	entries, err := os.ReadDir(args.OutputDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("output after overflow = %v, err = %v, want empty directory", entries, err)
	}

	args.Count = 1

	err = runBatch(args, logger)
	if err != nil {
		t.Fatalf("runBatch() with count 1: %v", err)
	}

	entries, err = os.ReadDir(args.OutputDir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "cover-18446744073709551615.png" {
		t.Errorf("output at MaxUint64 = %v, err = %v, want cover-18446744073709551615.png", entries, err)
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
		{"render error", `{"width":0}`, "render image: render dimensions must be positive"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			broken := writeBatchConfig(t, dir, "broken.json", tt.contents)
			args := cli.BatchArgs{ConfigPaths: []string{first, broken, last}, Count: 2, OutputDir: filepath.Join(dir, "results")}

			err := runBatch(args, slog.New(slog.DiscardHandler))

			if err == nil || !strings.Contains(err.Error(), tt.want) || !strings.Contains(err.Error(), broken) {
				t.Errorf("runBatch() error = %v, want %q for %s", err, tt.want, broken)
			}
			entries, err := os.ReadDir(args.OutputDir)
			if err != nil || len(entries) != 2 || entries[0].Name() != "first-42.png" || entries[1].Name() != "first-43.png" {
				t.Fatalf("output after batch error = %v, err = %v, want first-42.png and first-43.png", entries, err)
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
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 || entries[0].Name() != "cover-5.png" || entries[1].Name() != "cover-6.png" {
		t.Errorf("output after collision = %v, err = %v, want cover-5.png and cover-6.png", entries, err)
	}
}

func TestRunBatchCannotCreateOutputDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("create file at output directory path: %v", err)
	}
	args := cli.BatchArgs{Count: 1, OutputDir: path}

	err := runBatch(args, slog.New(slog.DiscardHandler))

	if err == nil || !strings.Contains(err.Error(), "prepare batch output directory") {
		t.Errorf("runBatch() error = %v, want output directory creation error", err)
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
	if !reflect.DeepEqual(second, want) || reflect.DeepEqual(second, first) {
		t.Error("batch PNG for seed 43 must match single generation and differ from batch seed 42")
	}
}

func writeBatchConfig(t *testing.T, dir, name, contents string) string {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write configuration %q: %v", path, err)
	}

	return path
}
