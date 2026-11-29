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
	for _, want := range []string{
		"All flags are optional", "flags override JSON", "built-in defaults", "Usage of mood-cover", "-width", "-output",
		"mood-cover batch --help",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("help is missing %q: %s", want, stdout.String())
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Errorf("directory after help = %v, err = %v, want empty directory", entries, err)
	}
}

func TestRunBatchExitCodes(t *testing.T) {
	tests := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"help", []string{"--help"}, 0, "Usage of mood-cover batch"},
		{"CLI syntax", []string{"--count=invalid"}, 2, "invalid value"},
		{"invalid count", []string{"--count=0"}, 1, "batch count must be positive"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := append([]string{"batch"}, tt.args...)

			code := run(args, &stdout, &stderr)

			if code != tt.code {
				t.Errorf("run() = %d, want %d, stdout = %q, stderr = %q", code, tt.code, stdout.String(), stderr.String())
			}
			if tt.code == 0 {
				if !strings.Contains(stdout.String(), tt.want) || stderr.Len() != 0 {
					t.Errorf("stdout = %q, stderr = %q, want help on stdout only", stdout.String(), stderr.String())
				}
			} else if stdout.Len() != 0 || !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("stdout = %q, stderr = %q, want error containing %q", stdout.String(), stderr.String(), tt.want)
			}
		})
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
			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("stderr = %q, want error containing %q", stderr.String(), tt.want)
			}
			if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("output path after failure: %v, want fs.ErrNotExist", err)
			}
		})
	}
}
