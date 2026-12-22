// Package flame defines the mathematical primitives for fractal flames.
package flame

import "math"

// Point represents a point in the two-dimensional plane.
type Point struct {
	X, Y float64
}

// IsFinite reports whether both coordinates are finite.
func (p Point) IsFinite() bool {
	return isFinite(p.X) && isFinite(p.Y)
}

func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
