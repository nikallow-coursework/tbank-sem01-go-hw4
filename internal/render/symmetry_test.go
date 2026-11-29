package render

import (
	"math"
	"moodcover/internal/flame"
	"testing"
)

func TestMakeRotationsCount(t *testing.T) {
	for _, k := range []int{1, 2, 3, 8} {
		if got := len(makeRotations(k)); got != k-1 {
			t.Errorf("makeRotations(%d) returned %d rotations, want %d", k, got, k-1)
		}
	}
}

func TestQuarterTurnRotations(t *testing.T) {
	point := flame.Point{X: 2}
	tests := []struct {
		i    int
		want flame.Point
	}{
		{i: 2, want: flame.Point{Y: 2}},
		{i: 4, want: flame.Point{X: -2}},
		{i: 6, want: flame.Point{Y: -2}},
	}

	rotations := makeRotations(8)

	for _, tt := range tests {
		if got := rotations[tt.i-1].apply(point); got != tt.want {
			t.Errorf("%d-degree rotation of %+v = %+v, want exactly %+v", tt.i*45, point, got, tt.want)
		}
	}
}

func TestThirdTurnRotations(t *testing.T) {
	point := flame.Point{X: 2, Y: 2}
	offset := math.Sqrt(3)
	want := []flame.Point{{X: -1 - offset, Y: -1 + offset}, {X: -1 + offset, Y: -1 - offset}}
	const tolerance = 1e-14

	rotations := makeRotations(3)

	for i, p := range want {
		got := rotations[i].apply(point)
		if distance := math.Hypot(got.X-p.X, got.Y-p.Y); !(distance <= tolerance) {
			t.Errorf("%d-degree rotation of %+v = %+v, want %+v within %g", (i+1)*120, point, got, p, tolerance)
		}
	}
}

func TestRotationsPreserveDistanceFromOrigin(t *testing.T) {
	point := flame.Point{X: -3, Y: 4}
	const tolerance = 1e-14

	for i, r := range makeRotations(7) {
		got := r.apply(point)

		if distance := math.Hypot(got.X, got.Y); !(math.Abs(distance-5) <= tolerance) {
			t.Errorf("rotation %d of %+v has distance %g from origin, want 5 within %g", i+1, point, distance, tolerance)
		}
	}
}
