package flame

import (
	"math"
	"testing"
)

func TestAffineApply(t *testing.T) {
	const tolerance = 1e-12

	tests := []struct {
		name   string
		affine Affine
		point  Point
		want   Point
	}{
		{
			name:   "identity",
			affine: Affine{A: 1, E: 1},
			point:  Point{X: 2, Y: 3},
			want:   Point{X: 2, Y: 3},
		},
		{
			name:   "translation",
			affine: Affine{A: 1, C: 2, E: 1, F: 3},
			point:  Point{X: 1, Y: 1},
			want:   Point{X: 3, Y: 4},
		},
		{
			name:   "scaling",
			affine: Affine{A: 2, E: 3},
			point:  Point{X: 2, Y: 3},
			want:   Point{X: 4, Y: 9},
		},
		{
			name:   "rotation",
			affine: Affine{B: -1, D: 1},
			point:  Point{X: 2, Y: 3},
			want:   Point{X: -3, Y: 2},
		},
		{
			name:   "reflection",
			affine: Affine{A: -1, E: 1},
			point:  Point{X: 2, Y: 3},
			want:   Point{X: -2, Y: 3},
		},
		{
			name:   "projection",
			affine: Affine{A: 1},
			point:  Point{X: 2, Y: 3},
			want:   Point{X: 2},
		},
		{
			name:   "zero transformation",
			affine: Affine{},
			point:  Point{X: 2, Y: 3},
			want:   Point{},
		},
		{
			name: "general transformation",
			affine: Affine{
				A: 2, B: 3, C: 4,
				D: 5, E: 6, F: 7,
			},
			point: Point{X: 2, Y: -1},
			want:  Point{X: 5, Y: 11},
		},
		{
			name: "fractional transformation",
			affine: Affine{
				A: 0.5, B: 0.25, C: 0.1,
				D: -0.25, E: 0.5, F: -0.2,
			},
			point: Point{X: 2, Y: -1},
			want:  Point{X: 0.85, Y: -1.2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.affine.Apply(tt.point)

			assertPointNear(t, got, tt.want, tolerance, 0)
		})
	}
}

func TestAffineIsFinite(t *testing.T) {
	tests := []struct {
		name   string
		affine Affine
		want   bool
	}{
		{name: "zero coefficients", affine: Affine{}, want: true},
		{name: "projection with a negative coefficient", affine: Affine{A: -1}, want: true},
		{name: "coefficients greater than one in magnitude", affine: Affine{B: 2, E: -3}, want: true},
		{
			name:   "very large and very small coefficients",
			affine: Affine{C: math.MaxFloat64, D: -math.SmallestNonzeroFloat64},
			want:   true,
		},
		{name: "NaN in A", affine: Affine{A: math.NaN()}, want: false},
		{name: "positive infinity in B", affine: Affine{B: math.Inf(1)}, want: false},
		{name: "negative infinity in C", affine: Affine{C: math.Inf(-1)}, want: false},
		{name: "NaN in D", affine: Affine{D: math.NaN()}, want: false},
		{name: "positive infinity in E", affine: Affine{E: math.Inf(1)}, want: false},
		{name: "negative infinity in F", affine: Affine{F: math.Inf(-1)}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.affine.IsFinite()

			if got != tt.want {
				t.Errorf("Affine%+v.IsFinite() = %t, want %t", tt.affine, got, tt.want)
			}
		})
	}
}

func TestAffineApplyOverflow(t *testing.T) {
	affine := Affine{A: math.MaxFloat64, E: 1}
	point := Point{X: 2, Y: 1}

	if !affine.IsFinite() || !point.IsFinite() {
		t.Fatalf("overflow test requires finite inputs, got affine %+v and point %+v", affine, point)
	}

	got := affine.Apply(point)

	if got.IsFinite() {
		t.Errorf("Affine.Apply(%+v) = %+v, want a non-finite point after overflow", point, got)
	}
}
