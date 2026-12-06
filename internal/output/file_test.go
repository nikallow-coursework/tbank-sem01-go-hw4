package output

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "report.md")
	for _, content := range []string{"# First benchmark\n", "# New\n"} {
		err := WriteFile(path, func(w io.Writer) error {
			_, err := io.WriteString(w, content)
			return err
		})
		if err != nil {
			t.Fatalf("WriteFile(): %v", err)
		}

		data, err := fs.ReadFile(os.DirFS(dir), "nested/report.md")
		if err != nil || string(data) != content {
			t.Errorf("output = (%q, %v), want (%q, nil)", data, err, content)
		}
	}
}

func TestWriteFileReturnsWriteError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.md")
	cause := errors.New("callback failed")

	err := WriteFile(path, func(w io.Writer) error {
		if _, err := io.WriteString(w, "partial content"); err != nil {
			return err
		}
		return cause
	})
	if !errors.Is(err, cause) {
		t.Errorf("WriteFile() = %v, want %v", err, cause)
	}
}
