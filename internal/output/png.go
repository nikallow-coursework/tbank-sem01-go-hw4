// Package output writes application results to disk.
package output

import (
	"image"
	"image/png"
	"io"
)

// SavePNG saves an image, replacing an existing file.
func SavePNG(path string, img image.Image) error {
	return WriteFile(path, func(w io.Writer) error {
		return png.Encode(w, img)
	})
}
