package output

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestSavePNG(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "image.png")
	bounds := image.Rect(0, 0, 2, 2)
	img := image.NewRGBA(bounds)
	img.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	img.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	img.SetRGBA(0, 1, color.RGBA{B: 255, A: 255})
	img.SetRGBA(1, 1, color.RGBA{R: 255, G: 255, A: 255})

	err := SavePNG(path, img)
	if err != nil {
		t.Fatalf("SavePNG() = %v, want nil", err)
	}

	data, err := fs.ReadFile(os.DirFS(dir), "image.png")
	if err != nil {
		t.Fatalf("read saved PNG: %v", err)
	}

	decoded, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode saved PNG: %v", err)
	}
	if got := decoded.Bounds(); got != bounds {
		t.Fatalf("decoded bounds = %v, want %v", got, bounds)
	}

	for y := range bounds.Dy() {
		for x := range bounds.Dx() {
			got := color.RGBA64Model.Convert(decoded.At(x, y))
			want := color.RGBA64Model.Convert(img.RGBAAt(x, y))
			if got != want {
				t.Errorf("pixel (%d, %d) = %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestSavePNGCreateError(t *testing.T) {
	path := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))

	err := SavePNG(path, img)

	if pathErr, ok := errors.AsType[*fs.PathError](err); !ok || pathErr.Path != path {
		t.Errorf("SavePNG() = %v, want a file error for %q", err, path)
	}
}

func TestSavePNGEncodeError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "image.png")
	img := image.NewRGBA(image.Rect(0, 0, 0, 0))

	err := SavePNG(path, img)

	if _, ok := errors.AsType[png.FormatError](err); !ok {
		t.Errorf("SavePNG() = %v, want png.FormatError", err)
	}
}
