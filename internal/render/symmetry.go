package render

import (
	"math"
	"moodcover/internal/flame"
)

type rotation struct {
	cos, sin float64
}

// makeRotations precomputes all non-identity rotations for a positive symmetry order.
func makeRotations(k int) []rotation {
	rotations := make([]rotation, k-1)

	for i := 1; i < k; i++ {
		switch {
		case k%4 == 0 && i == k/4:
			rotations[i-1] = rotation{cos: 0, sin: 1}
		case k%2 == 0 && i == k/2:
			rotations[i-1] = rotation{cos: -1, sin: 0}
		case k%4 == 0 && i == k-k/4:
			rotations[i-1] = rotation{cos: 0, sin: -1}
		default:
			angle := 2 * math.Pi * float64(i) / float64(k)
			sin, cos := math.Sincos(angle)
			rotations[i-1] = rotation{cos: cos, sin: sin}
		}
	}

	return rotations
}

// apply rotates a point around the origin.
func (r rotation) apply(p flame.Point) flame.Point {
	return flame.Point{
		X: p.X*r.cos - p.Y*r.sin,
		Y: p.X*r.sin + p.Y*r.cos,
	}
}
