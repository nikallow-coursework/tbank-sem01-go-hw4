// Package output writes generated images to disk.
package output

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
)

// SavePNG saves an image without overwriting an existing file.
func SavePNG(path string, img image.Image) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- Only creates a new file at the caller's chosen path.
	if err != nil {
		return fmt.Errorf("create PNG: %w", err)
	}

	encodeErr := png.Encode(file, img)
	closeErr := file.Close()
	if encodeErr == nil && closeErr == nil {
		return nil
	}

	if encodeErr != nil {
		encodeErr = fmt.Errorf("encode PNG: %w", encodeErr)
	}
	if closeErr != nil {
		closeErr = fmt.Errorf("close PNG: %w", closeErr)
	}

	return errors.Join(encodeErr, closeErr, os.Remove(path))
}
