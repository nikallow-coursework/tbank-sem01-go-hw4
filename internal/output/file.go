package output

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// WriteNew creates and closes a new file, removing it if writing or closing fails.
// The parent directory must exist. The callback writes synchronously and
// must return write errors without closing or retaining the writer.
func WriteNew(path string, write func(io.Writer) error) error {
	return writeNew(path, "output file", write)
}

func writeNew(path, kind string, write func(io.Writer) error) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- Only creates a new file at the caller's chosen path.
	if err != nil {
		return fmt.Errorf("create %s: %w", kind, err)
	}

	writeErr := write(file)
	closeErr := file.Close()
	if writeErr == nil && closeErr == nil {
		return nil
	}

	if removeErr := os.Remove(path); removeErr != nil {
		return errors.Join(writeErr, closeErr, fmt.Errorf("remove incomplete output: %w", removeErr))
	}

	return errors.Join(writeErr, closeErr)
}
