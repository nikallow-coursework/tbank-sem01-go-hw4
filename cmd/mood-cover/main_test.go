package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	var stdout, stderr bytes.Buffer

	code := run([]string{"--help"}, &stdout, &stderr)

	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("run() = %d, stderr = %q, want status 0 and empty stderr", code, stderr.String())
	}
	for _, want := range []string{"All flags are optional", "flags override JSON", "built-in defaults", "Usage of mood-cover", "-width", "-output"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help is missing %q: %s", want, stdout.String())
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("directory after help = %v, err = %v, want empty directory", entries, err)
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "invalid.json"), []byte(`{"width":`), 0o600); err != nil {
		t.Fatalf("write invalid configuration: %v", err)
	}

	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"CLI syntax", []string{"--width", "wide"}, 2, "invalid value"},
		{"JSON load", []string{"--config", filepath.Join(dir, "invalid.json")}, 1, "decode config"},
		{"final configuration", []string{"--width", "0"}, 1, "render dimensions must be positive"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "image.png")
			args := append([]string{"--output", path}, tt.args...)
			var stdout, stderr bytes.Buffer

			code := run(args, &stdout, &stderr)

			if code != tt.code || stdout.Len() != 0 {
				t.Errorf("run() = %d, stdout = %q, want status %d and empty stdout", code, stdout.String(), tt.code)
			}
			log := stderr.String()
			if strings.Count(log, "Error:") != 1 || strings.Count(log, tt.want) != 1 {
				t.Errorf("stderr = %q, want one error containing %q", log, tt.want)
			}
			if strings.Contains(log, "Rendering completed") || strings.Contains(log, "PNG saved") {
				t.Errorf("unexpected success messages in stderr: %s", log)
			}
			if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("output path after failure: %v, want fs.ErrNotExist", err)
			}
		})
	}
}
