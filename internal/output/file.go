package output

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteFile creates parent directories and writes a file, replacing its previous contents.
// The callback must return write errors without closing or retaining the writer.
func WriteFile(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) // #nosec G304 -- Writes to the caller's chosen output path.
	if err != nil {
		return fmt.Errorf("create output file: %w", err)
	}

	writeErr := write(file)
	return errors.Join(writeErr, file.Close())
}
