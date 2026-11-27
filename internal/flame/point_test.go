package flame

import (
	"math"
	"testing"
)

func TestPointIsFinite(t *testing.T) {
	tests := []struct {
		name  string
		point Point
		want  bool
	}{
		{name: "zero point", point: Point{}, want: true},
		{name: "signed zero", point: Point{X: math.Copysign(0, -1)}, want: true},
		{name: "positive and negative coordinates", point: Point{X: 2, Y: -3}, want: true},
		{name: "fractional coordinates", point: Point{X: -0.25, Y: 0.5}, want: true},
		{name: "very large coordinates", point: Point{X: math.MaxFloat64, Y: -math.MaxFloat64}, want: true},
		{
			name:  "very small coordinates",
			point: Point{X: math.SmallestNonzeroFloat64, Y: -math.SmallestNonzeroFloat64},
			want:  true,
		},
		{name: "NaN in X", point: Point{X: math.NaN()}, want: false},
		{name: "NaN in Y", point: Point{Y: math.NaN()}, want: false},
		{name: "positive infinity in X", point: Point{X: math.Inf(1)}, want: false},
		{name: "positive infinity in Y", point: Point{Y: math.Inf(1)}, want: false},
		{name: "negative infinity in X", point: Point{X: math.Inf(-1)}, want: false},
		{name: "negative infinity in Y", point: Point{Y: math.Inf(-1)}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.point.IsFinite()

			if got != tt.want {
				t.Errorf("Point%+v.IsFinite() = %t, want %t", tt.point, got, tt.want)
			}
		})
	}
}
