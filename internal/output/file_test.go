package output

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteNew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "report.md")
	const content = "# Benchmark\n"

	err := WriteNew(path, func(w io.Writer) error {
		_, err := io.WriteString(w, content)
		return err
	})
	if err != nil {
		t.Fatalf("WriteNew(): %v", err)
	}

	data, err := fs.ReadFile(os.DirFS(dir), "report.md")
	if err != nil || string(data) != content {
		t.Errorf("output = (%q, %v), want (%q, nil)", data, err, content)
	}
}

func TestWriteNewRemovesIncompleteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "incomplete.md")
	cause := errors.New("callback failed")

	err := WriteNew(path, func(w io.Writer) error {
		if _, err := io.WriteString(w, "partial content"); err != nil {
			return err
		}

		return cause
	})

	if !errors.Is(err, cause) {
		t.Errorf("WriteNew() = %v, want %v", err, cause)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Lstat() after write error = %v, want fs.ErrNotExist", err)
	}
}
