package flame

import (
	"math"
	"testing"
)

func assertPointNear(t *testing.T, got, want Point, absTolerance, relTolerance float64) {
	t.Helper()

	for _, coordinate := range []struct {
		name string
		got  float64
		want float64
	}{
		{name: "X", got: got.X, want: want.X},
		{name: "Y", got: got.Y, want: want.Y},
	} {
		if !isFinite(coordinate.got) || !isFinite(coordinate.want) {
			t.Errorf("coordinate %s = %g, want %g (both values must be finite)", coordinate.name, coordinate.got, coordinate.want)
			continue
		}

		tolerance := max(absTolerance, relTolerance*math.Abs(coordinate.want))
		if math.Abs(coordinate.got-coordinate.want) > tolerance {
			t.Errorf("coordinate %s = %g, want %g within tolerance %g", coordinate.name, coordinate.got, coordinate.want, tolerance)
		}
	}
}
