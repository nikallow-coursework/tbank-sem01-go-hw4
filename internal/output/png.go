// Package output writes application results to disk.
package output

import (
	"fmt"
	"image"
	"image/png"
	"io"
)

// SavePNG saves an image without overwriting an existing file.
func SavePNG(path string, img image.Image) error {
	return writeNew(path, "PNG", func(w io.Writer) error {
		if err := png.Encode(w, img); err != nil {
			return fmt.Errorf("encode PNG: %w", err)
		}

		return nil
	})
}
