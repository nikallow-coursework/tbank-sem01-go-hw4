package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCheckPNGPath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "existing.png")
	if err := os.WriteFile(file, []byte("existing file"), 0o600); err != nil {
		t.Fatalf("write existing file: %v", err)
	}
	directory := filepath.Join(dir, "directory.png")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatalf("create existing directory: %v", err)
	}

	tests := []struct {
		name string
		path string
		want string
	}{
		{"free path", filepath.Join(dir, "new.png"), ""},
		{"empty path", "", "path is empty"},
		{"wrong extension", filepath.Join(dir, "image.jpg"), "must have a .png extension"},
		{"missing parent", filepath.Join(dir, "missing", "image.png"), "stat output parent"},
		{"file as parent", filepath.Join(file, "image.png"), "output parent"},
		{"existing file", file, "already exists"},
		{"existing directory", directory, "already exists"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkPNGPath(tt.path)

			if tt.want == "" {
				if err != nil {
					t.Fatalf("checkPNGPath(%q) = %v, want nil", tt.path, err)
				}
				if _, statErr := os.Lstat(tt.path); !errors.Is(statErr, fs.ErrNotExist) {
					t.Errorf("free path after check: %v, want fs.ErrNotExist", statErr)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("checkPNGPath(%q) = %v, want error containing %q", tt.path, err, tt.want)
			}
		})
	}
}

func TestCheckPNGPathRejectsSymlinks(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "target")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("write symlink target: %v", err)
	}

	targets := map[string]string{
		"existing target": file,
		"missing target":  filepath.Join(dir, "missing"),
	}
	for name, target := range targets {
		t.Run(name, func(t *testing.T) {
			link := filepath.Join(t.TempDir(), "link.png")
			if err := os.Symlink(target, link); err != nil {
				t.Fatalf("create symlink: %v", err)
			}

			err := checkPNGPath(link)

			if !errors.Is(err, fs.ErrExist) {
				t.Errorf("checkPNGPath(%q) = %v, want fs.ErrExist", link, err)
			}
		})
	}
}

func TestCheckPNGPathPreservesSymlinkParentTraversal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows normalizes .. before resolving directory symlinks")
	}

	dir := t.TempDir()
	target := filepath.Join(dir, "real", "nested")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatalf("create symlink target: %v", err)
	}
	if err := os.Mkdir(filepath.Join(dir, "real", "out"), 0o700); err != nil {
		t.Fatalf("create output directory: %v", err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("create directory symlink: %v", err)
	}

	// Assemble the path without cleaning away the link/.. traversal.
	sep := string(filepath.Separator)
	path := link + sep + ".." + sep + "out" + sep + "image.png"
	cleaned := filepath.Clean(path)

	if err := checkPNGPath(path); err != nil {
		t.Errorf("checkPNGPath(%q) = %v, want nil for existing parent real/out", path, err)
	}
	if err := checkPNGPath(cleaned); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("checkPNGPath(%q) = %v, want fs.ErrNotExist for missing parent out", cleaned, err)
	}
}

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
	for _, want := range []string{"width=48", "height=32", "iterations=5000", "seed=42", path} {
		if !strings.Contains(log, want) {
			t.Errorf("stderr is missing %q: %s", want, log)
		}
	}
	for _, stage := range []string{"Rendering started", "Rendering completed", "Saving PNG", "PNG saved"} {
		_, rest, found := strings.Cut(log, stage)
		if !found {
			t.Fatalf("stderr is missing the next stage %q: %s", stage, stderr.String())
		}
		log = rest
	}
}

func TestRunRejectsOverwriteBeforeRendering(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "image.png")
	const original = "keep these bytes"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatalf("write existing output: %v", err)
	}
	var stdout, stderr bytes.Buffer

	code := run([]string{"--output", path, "--width", "0"}, &stdout, &stderr)

	if code != 1 || !strings.Contains(stderr.String(), "already exists") || strings.Contains(stderr.String(), "Rendering started") {
		t.Errorf("run() = %d, stderr = %q, want status 1 and an output path error before rendering", code, stderr.String())
	}
	data, err := os.ReadFile(path) // #nosec G304 -- The test creates this file under t.TempDir.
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
