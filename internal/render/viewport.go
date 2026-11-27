package render

import (
	"errors"
	"math"
	"moodcover/internal/flame"
)

// viewport maps a centered mathematical rectangle to a row-major pixel grid.
type viewport struct {
	width, height int
	ax, ay        float64
}

// newViewport sets the mathematical half-extent along the shorter image dimension.
// The aspect ratio determines the half-extent along the other dimension.
func newViewport(w, h int, extent float64) (viewport, error) {
	if w <= 0 || h <= 0 {
		return viewport{}, errors.New("viewport dimensions must be positive")
	}
	if w > math.MaxInt/h {
		return viewport{}, errors.New("viewport pixel count overflows int")
	}
	if extent <= 0 || math.IsNaN(extent) || math.IsInf(extent, 0) {
		return viewport{}, errors.New("viewport half-extent must be finite and positive")
	}

	shortest := float64(min(w, h))

	// Compute aspect ratios before scaling to avoid intermediate overflow.
	ax := extent * (float64(w) / shortest)
	ay := extent * (float64(h) / shortest)
	if ax <= 0 || ay <= 0 || math.IsInf(ax, 0) || math.IsInf(ay, 0) {
		return viewport{}, errors.New("viewport half-width and half-height must be finite and positive")
	}

	return viewport{width: w, height: h, ax: ax, ay: ay}, nil
}

// index maps p to a row-major pixel index.
// The left and top edges are included, the right and bottom edges are excluded.
// Points outside the viewport or rounded outside the pixel grid return 0, false.
func (v viewport) index(p flame.Point) (int, bool) {
	if !(p.X >= -v.ax && p.X < v.ax &&
		p.Y > -v.ay && p.Y <= v.ay) {
		return 0, false
	}

	width, height := float64(v.width), float64(v.height)
	pixelX := (1 + p.X/v.ax) * 0.5 * width
	pixelY := (1 - p.Y/v.ay) * 0.5 * height

	// Reject rounded coordinates before converting them to integers.
	if !(pixelX >= 0 && pixelX < width &&
		pixelY >= 0 && pixelY < height) {
		return 0, false
	}

	x, y := int(pixelX), int(pixelY)
	if x < 0 || x >= v.width || y < 0 || y >= v.height {
		return 0, false
	}

	return y*v.width + x, true
}
