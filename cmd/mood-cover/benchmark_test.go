package main

import (
	"bytes"
	"errors"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunBenchmark(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("config.json", []byte(`{"width": 24, "height": 16, "iterations": 120,
		"threads": 0, "output": "ignored.png", "seed": 42}`), 0o600); err != nil {
		t.Fatal(err)
	}
	outputDir := filepath.Join("nested", "results")
	args := []string{
		"benchmark", "--config=config.json", "--threads=4,1,2", "--repeats=3",
		"--output=" + filepath.Join(outputDir, "benchmark.md"),
	}
	var stdout, stderr bytes.Buffer

	code := run(args, &stdout, &stderr)

	if code != 0 || stdout.Len() != 0 {
		t.Fatalf("run() = %d, stdout = %q, stderr = %q, want success", code, stdout.String(), stderr.String())
	}
	entries, err := os.ReadDir(outputDir)
	if err != nil || len(entries) != 4 {
		t.Fatalf("output entries = %v, error = %v, want three PNGs and a report", entries, err)
	}
	for _, file := range []string{"benchmark-4-threads.png", "benchmark-1-threads.png", "benchmark-2-threads.png"} {
		img := decodeTestPNG(t, filepath.Join(outputDir, file))
		if got := img.Bounds().Size(); got != image.Pt(24, 16) {
			t.Errorf("%s size = %v, want 24x16", file, got)
		}
	}
	if _, statErr := os.Lstat("ignored.png"); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("output from JSON should be ignored, Lstat returned %v", statErr)
	}

	report, err := fs.ReadFile(os.DirFS(outputDir), "benchmark.md")
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	text := string(report)
	four := strings.Index(text, "(benchmark-4-threads.png)")
	one := strings.Index(text, "(benchmark-1-threads.png)")
	two := strings.Index(text, "(benchmark-2-threads.png)")
	if four < 0 || four >= one || one >= two || !strings.Contains(text, "Seed: 42") {
		t.Errorf("report should list modes in order 4,1,2 with seed 42:\n%s", text)
	}
}

func TestRunBenchmarkPreflightConflict(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.WriteFile("config.json", []byte(`{"width": 8, "height": 8, "iterations": 8}`), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, kind := range []string{"file", "directory", "dangling symlink"} {
		t.Run(kind, func(t *testing.T) {
			outputDir := t.TempDir()
			conflict := filepath.Join(outputDir, "benchmark-2-threads.png")
			switch kind {
			case "file":
				if err := os.WriteFile(conflict, []byte("existing"), 0o600); err != nil {
					t.Fatal(err)
				}
			case "directory":
				if err := os.Mkdir(conflict, 0o750); err != nil {
					t.Fatal(err)
				}
			case "dangling symlink":
				if err := os.Symlink("missing.png", conflict); err != nil {
					t.Skipf("symlink unavailable: %v", err)
				}
			}
			var stderr bytes.Buffer

			code := run([]string{
				"benchmark", "--config=config.json", "--threads=1,2", "--repeats=1",
				"--output=" + filepath.Join(outputDir, "benchmark.md"),
			}, io.Discard, &stderr)

			if code != 1 || !strings.Contains(stderr.String(), "benchmark-2-threads.png") ||
				strings.Contains(stderr.String(), "Benchmark mode started") {
				t.Errorf("run() = %d, stderr = %q, want conflict before rendering", code, stderr.String())
			}
			entries, err := os.ReadDir(outputDir)
			if err != nil || len(entries) != 1 || entries[0].Name() != filepath.Base(conflict) {
				t.Fatalf("outputs after conflict = %v, error = %v, want only original entry", entries, err)
			}
			if kind == "file" {
				data, err := fs.ReadFile(os.DirFS(outputDir), filepath.Base(conflict))
				if err != nil || string(data) != "existing" {
					t.Errorf("existing file = (%q, %v), want unmodified contents", data, err)
				}
			}
		})
	}
}

func TestRunBenchmarkRollback(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	// A 12x8 render uses 3456 buffer bytes for one worker and 6528 for two.
	if err := os.WriteFile("config.json", []byte(`{"width": 12, "height": 8, "iterations": 20,
		"buffer_budget_bytes": 4096}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("results", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("results", "keep.txt"), []byte("existing"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer

	code := run([]string{
		"benchmark", "--config=config.json", "--threads=1,2", "--repeats=1",
		"--output=results/benchmark.md",
	}, io.Discard, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "Benchmark PNG saved") ||
		!strings.Contains(stderr.String(), "benchmark with 2 workers: repeat 1: render buffers") {
		t.Errorf("run() = %d, stderr = %q, want a saved PNG followed by a budget error", code, stderr.String())
	}
	entries, err := os.ReadDir("results")
	if err != nil || len(entries) != 1 || entries[0].Name() != "keep.txt" {
		t.Errorf("outputs after rollback = %v, error = %v, want only the unrelated file", entries, err)
	}
}

func TestRunBenchmarkArgumentAndPreparationExitCodes(t *testing.T) {
	tests := []struct {
		arg  string
		code int
		want string
	}{
		{"--threads=2", 2, "must include the baseline"},
		{"--output=report.txt", 1, "must have a .md extension"},
		{"--output=.md", 1, "must have a nonempty report name"},
		{"--output=report.md/", 1, "must have a .md extension"},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run([]string{"benchmark", tt.arg}, &stdout, &stderr)

			if code != tt.code || stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.want) ||
				strings.Contains(stderr.String(), "Benchmark mode started") {
				t.Errorf("run() = %d, stdout = %q, stderr = %q, want code %d and %q before rendering",
					code, stdout.String(), stderr.String(), tt.code, tt.want)
			}
		})
	}
}
