package flame

import (
	"math"
	"testing"
)

func TestVariationsAtUnitX(t *testing.T) {
	point := Point{X: 1}
	tests := []struct {
		name  string
		apply variation
		want  Point
	}{
		{name: "linear", apply: linear, want: Point{X: 1}},
		{name: "sinusoidal", apply: sinusoidal, want: Point{X: 0.8414709848078965}},
		{name: "spherical", apply: spherical, want: Point{X: 1}},
		{name: "swirl", apply: swirl, want: Point{X: 0.8414709848078965, Y: 0.5403023058681398}},
		{name: "horseshoe", apply: horseshoe, want: Point{X: 1}},
		{name: "polar", apply: polar, want: Point{X: 0.5}},
		{name: "heart", apply: heart, want: Point{X: 1}},
		{name: "disk", apply: disk, want: Point{Y: -0.5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.apply(point)

			if !ok {
				t.Fatalf("%s(%+v) = (%+v, false), want a valid point", tt.name, point, got)
			}
			assertPointNear(t, got, tt.want, 1e-12, 1e-12)
		})
	}
}

func TestVariationsAtOrigin(t *testing.T) {
	point := Point{}
	tests := []struct {
		name  string
		apply variation
		want  bool
	}{
		{name: "linear", apply: linear, want: true},
		{name: "sinusoidal", apply: sinusoidal, want: true},
		{name: "spherical", apply: spherical, want: false},
		{name: "swirl", apply: swirl, want: true},
		{name: "horseshoe", apply: horseshoe, want: true},
		{name: "polar", apply: polar, want: false},
		{name: "heart", apply: heart, want: true},
		{name: "disk", apply: disk, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.apply(point)

			if got != (Point{}) || ok != tt.want {
				t.Errorf("%s(%+v) = (%+v, %t), want (Point{}, %t)", tt.name, point, got, ok, tt.want)
			}
		})
	}
}

func TestVariationControlPoints(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	tests := []struct {
		name  string
		apply variation
		point Point
		want  Point
	}{
		{name: "linear mixed coordinates", apply: linear, point: Point{X: -2, Y: 0.5}, want: Point{X: -2, Y: 0.5}},
		{
			name:  "sinusoidal mixed coordinates",
			apply: sinusoidal,
			point: Point{X: -math.Pi / 6, Y: math.Pi / 2},
			want:  Point{X: -0.5, Y: 1},
		},
		{name: "spherical mixed coordinates", apply: spherical, point: Point{X: 3, Y: 4}, want: Point{X: 0.12, Y: 0.16}},
		{
			name:  "swirl mixed coordinates",
			apply: swirl,
			point: Point{X: 1, Y: 1},
			want:  Point{X: 1.325444263372824, Y: 0.4931505902785393},
		},
		{name: "horseshoe positive X", apply: horseshoe, point: Point{X: 3, Y: 4}, want: Point{X: -1.4, Y: 4.8}},
		{name: "horseshoe negative X", apply: horseshoe, point: Point{X: -3, Y: 4}, want: Point{X: -1.4, Y: -4.8}},
		{name: "polar negative Y axis", apply: polar, point: Point{Y: -1}, want: Point{X: 1}},
		{name: "polar signed zero", apply: polar, point: Point{X: negativeZero, Y: -1}, want: Point{X: 1}},
		{
			name:  "polar lower right quadrant",
			apply: polar,
			point: Point{X: 1, Y: -1},
			want:  Point{X: 0.75, Y: math.Sqrt2 - 1},
		},
		{name: "heart negative X axis", apply: heart, point: Point{X: -1}, want: Point{X: -1}},
		{name: "heart negative Y axis", apply: heart, point: Point{Y: -1}, want: Point{Y: 1}},
		{name: "heart signed zero", apply: heart, point: Point{X: negativeZero, Y: -0.5}, want: Point{X: 0.5}},
		{name: "heart diagonal", apply: heart, point: Point{X: math.Sqrt2, Y: math.Sqrt2}, want: Point{X: 2}},
		{name: "disk negative X axis", apply: disk, point: Point{X: -1}, want: Point{Y: 0.5}},
		{name: "disk negative Y axis", apply: disk, point: Point{Y: -0.5}, want: Point{X: 1}},
		{name: "disk signed zero", apply: disk, point: Point{X: negativeZero, Y: -0.5}, want: Point{X: 1}},
		{
			name:  "disk lower right quadrant",
			apply: disk,
			point: Point{X: math.Sqrt2 / 4, Y: -math.Sqrt2 / 4},
			want:  Point{X: 0.75},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.apply(tt.point)

			if !ok {
				t.Fatalf("variation(%+v) = (%+v, false), want a valid point", tt.point, got)
			}
			assertPointNear(t, got, tt.want, 1e-12, 1e-12)
		})
	}
}

func TestVariationsAtExtremeScales(t *testing.T) {
	tests := []struct {
		name  string
		apply variation
		point Point
		want  Point
	}{
		{name: "spherical large input", apply: spherical, point: Point{X: 1e200}, want: Point{X: 1e-200}},
		{name: "spherical small input", apply: spherical, point: Point{X: 1e-200}, want: Point{X: 1e200}},
		{
			name:  "horseshoe large input",
			apply: horseshoe,
			point: Point{X: 3e200, Y: 4e200},
			want:  Point{X: -1.4e200, Y: 4.8e200},
		},
		{
			name:  "horseshoe small input",
			apply: horseshoe,
			point: Point{X: 3e-200, Y: 4e-200},
			want:  Point{X: -1.4e-200, Y: 4.8e-200},
		},
		{
			name:  "horseshoe X dominates",
			apply: horseshoe,
			point: Point{X: 1e200, Y: 1e-200},
			want:  Point{X: 1e200, Y: 2e-200},
		},
		{
			name:  "horseshoe Y dominates",
			apply: horseshoe,
			point: Point{X: 1e-200, Y: 1e200},
			want:  Point{X: -1e200, Y: 2e-200},
		},
		{
			name:  "horseshoe X dominates with negative Y",
			apply: horseshoe,
			point: Point{X: 1e200, Y: -1e-200},
			want:  Point{X: 1e200, Y: -2e-200},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.apply(tt.point)

			if !ok {
				t.Fatalf("variation(%+v) = (%+v, false), want a valid point", tt.point, got)
			}
			assertPointNear(t, got, tt.want, 0, 1e-12)
		})
	}
}
