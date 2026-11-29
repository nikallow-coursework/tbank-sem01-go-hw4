package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunGeneratesPNGFromJSONAndCLI(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	path := filepath.Join(dir, "image.png")
	const input = `{"width":100,"height":32,"iterations":5000,"seed":42,"symmetry":2,"threads":1}`
	if err := os.WriteFile(configPath, []byte(input), 0o600); err != nil {
		t.Fatalf("write test configuration: %v", err)
	}
	var stdout, stderr bytes.Buffer

	code := run([]string{"--config", configPath, "--width", "48", "--output", path}, &stdout, &stderr)

	if code != 0 || stdout.Len() != 0 {
		t.Fatalf("run() = %d, stdout = %q, stderr = %q, want status 0 and empty stdout", code, stdout.String(), stderr.String())
	}
	img := decodeTestPNG(t, path)
	if got, want := img.Bounds().Size(), image.Pt(48, 32); got != want {
		t.Errorf("PNG size = %v, want %v", got, want)
	}
	if !hasColoredPixel(img) {
		t.Error("generated PNG has no colored pixels")
	}

	log := stderr.String()
	for _, want := range []string{"Rendering started", "Rendering completed", "PNG saved"} {
		if !strings.Contains(log, want) {
			t.Errorf("stderr = %q, want log message %q", log, want)
		}
	}
}

func TestRunRejectsInvalidOutput(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name string
		path string
		want string
	}{
		{"wrong extension", filepath.Join(dir, "image.jpg"), "must have a .png extension"},
		{"trailing separator", filepath.Join(dir, "image.png") + string(filepath.Separator), "must have a .png extension"},
		{"missing parent", filepath.Join(dir, "missing", "image.png"), "create PNG"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run([]string{"--output", tt.path, "--width", "40", "--height", "24"}, &stdout, &stderr)

			if code != 1 || !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("run() = %d, stderr = %q, want status 1 and %q", code, stderr.String(), tt.want)
			}
			if _, err := os.Stat(tt.path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("output path after failure: %v, want fs.ErrNotExist", err)
			}
		})
	}
}

func TestRunPreservesUnresolvableOutputPath(t *testing.T) {
	dir := t.TempDir()
	parent := dir + "/missing/.."
	if _, err := os.Stat(parent); err == nil {
		t.Skip("the filesystem resolves the path lexically")
	} else if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat of unresolvable parent: %v", err)
	}
	path := parent + "/image.png"
	var stdout, stderr bytes.Buffer

	code := run([]string{"--output", path, "--width", "40", "--height", "24"}, &stdout, &stderr)

	if code != 1 || stdout.Len() != 0 || !strings.Contains(stderr.String(), "create PNG") || !strings.Contains(stderr.String(), path) {
		t.Errorf("run() = %d, stdout = %q, stderr = %q, want a file error for %q", code, stdout.String(), stderr.String(), path)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("directory after failed generation = %v, err = %v, want empty directory", entries, err)
	}
}

func TestRunRejectsOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "image.png")
	const original = "keep these bytes"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatalf("write existing output: %v", err)
	}
	var stdout, stderr bytes.Buffer

	code := run([]string{"--output", path, "--width", "40", "--height", "24"}, &stdout, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "create PNG") {
		t.Errorf("run() = %d, stderr = %q, want status 1 and a PNG creation error", code, stderr.String())
	}
	data, err := os.ReadFile(path) // #nosec G304 -- Reads the existing output under t.TempDir.
	if err != nil || string(data) != original {
		t.Errorf("existing file = %q, err = %v, want %q", data, err, original)
	}
}

func hasColoredPixel(img image.Image) bool {
	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r != g || g != b {
				return true
			}
		}
	}

	return false
}

func decodeTestPNG(t *testing.T, path string) image.Image {
	t.Helper()

	data, err := os.ReadFile(path) // #nosec G304 -- Callers pass test outputs under t.TempDir.
	if err != nil {
		t.Fatalf("read output PNG %q: %v", path, err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode output PNG %q: %v", path, err)
	}

	return img
}
