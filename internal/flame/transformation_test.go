package flame

import (
	"math"
	"strings"
	"testing"
)

func TestNewTransformationValidation(t *testing.T) {
	identity := Affine{A: 1, E: 1}

	tests := []struct {
		name          string
		affine        Affine
		variationName string
		want          string
	}{
		{name: "NaN affine coefficient", affine: Affine{A: math.NaN()}, variationName: "linear", want: "affine"},
		{
			name:          "positive infinity affine coefficient",
			affine:        Affine{C: math.Inf(1)},
			variationName: "linear",
			want:          "affine",
		},
		{
			name:          "negative infinity affine coefficient",
			affine:        Affine{F: math.Inf(-1)},
			variationName: "linear",
			want:          "affine",
		},
		{name: "unknown variation", affine: identity, variationName: "spiral", want: `unknown variation "spiral"`},
		{name: "empty variation name", affine: identity, variationName: "", want: "unknown variation"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewTransformation(tt.affine, tt.variationName)

			if got != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("NewTransformation() = (%v, %v), want nil and an error containing %q", got, err, tt.want)
			}
		})
	}
}

func TestTransformationApply(t *testing.T) {
	tests := []struct {
		name          string
		affine        Affine
		variationName string
		point         Point
		want          Point
	}{
		{
			name:          "horseshoe after translation",
			affine:        Affine{A: 1, C: 2, E: 1, F: 3},
			variationName: "horseshoe",
			point:         Point{X: 1, Y: 1},
			want:          Point{X: -1.4, Y: 4.8},
		},
		{
			name:          "linear after translation",
			affine:        Affine{A: 1, C: 2, E: 1, F: 3},
			variationName: "linear",
			point:         Point{X: 1, Y: 1},
			want:          Point{X: 3, Y: 4},
		},
		{
			name:          "linear after zero affine",
			affine:        Affine{},
			variationName: "linear",
			point:         Point{X: 1, Y: 1},
			want:          Point{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformation, err := NewTransformation(tt.affine, tt.variationName)
			if err != nil || transformation == nil {
				t.Fatalf("NewTransformation() = (%v, %v), want a transformation and no error", transformation, err)
			}

			got, ok := transformation.Apply(tt.point)

			if !ok {
				t.Fatalf("Apply(%+v) = (%+v, false), want a valid point", tt.point, got)
			}
			assertPointNear(t, got, tt.want, 1e-12, 1e-12)
		})
	}
}

func TestTransformationApplyRejectsNonFiniteInput(t *testing.T) {
	transformation, err := NewTransformation(Affine{A: 1, E: 1}, "linear")
	if err != nil {
		t.Fatalf("NewTransformation() returned an unexpected error: %v", err)
	}

	tests := []struct {
		name  string
		point Point
	}{
		{name: "NaN in X", point: Point{X: math.NaN(), Y: 1}},
		{name: "NaN in Y", point: Point{X: 1, Y: math.NaN()}},
		{name: "positive infinity in X", point: Point{X: math.Inf(1), Y: 1}},
		{name: "positive infinity in Y", point: Point{X: 1, Y: math.Inf(1)}},
		{name: "negative infinity in X", point: Point{X: math.Inf(-1), Y: 1}},
		{name: "negative infinity in Y", point: Point{X: 1, Y: math.Inf(-1)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := transformation.Apply(tt.point)

			if got != (Point{}) || ok {
				t.Errorf("Apply(%+v) = (%+v, %t), want (Point{}, false)", tt.point, got, ok)
			}
		})
	}
}

func TestTransformationApplyRejectsVariationOverflow(t *testing.T) {
	identity := Affine{A: 1, E: 1}
	largePoint := Point{X: math.MaxFloat64, Y: math.MaxFloat64}

	tests := []struct {
		name          string
		variationName string
		point         Point
	}{
		{name: "spherical result", variationName: "spherical", point: Point{X: math.SmallestNonzeroFloat64}},
		{name: "swirl squared radius", variationName: "swirl", point: Point{X: 1e200}},
		{name: "horseshoe result", variationName: "horseshoe", point: largePoint},
		{name: "polar radius", variationName: "polar", point: largePoint},
		{name: "heart radius", variationName: "heart", point: largePoint},
		{name: "heart phase", variationName: "heart", point: Point{Y: -math.MaxFloat64}},
		{name: "disk radius", variationName: "disk", point: largePoint},
		{name: "disk phase", variationName: "disk", point: Point{Y: math.MaxFloat64}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformation, err := NewTransformation(identity, tt.variationName)
			if err != nil {
				t.Fatalf("NewTransformation() returned an unexpected error: %v", err)
			}

			got, ok := transformation.Apply(tt.point)

			if got != (Point{}) || ok {
				t.Errorf("Apply(%+v) = (%+v, %t), want (Point{}, false)", tt.point, got, ok)
			}
		})
	}
}

func TestTransformationApplyRejectsInvalidComputations(t *testing.T) {
	tests := []struct {
		name          string
		affine        Affine
		variationName string
		point         Point
	}{
		{
			name:          "affine overflow",
			affine:        Affine{A: math.MaxFloat64, E: 1},
			variationName: "linear",
			point:         Point{X: 2, Y: 1},
		},
		{
			name:          "spherical after zero affine",
			affine:        Affine{},
			variationName: "spherical",
			point:         Point{X: 1, Y: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformation, err := NewTransformation(tt.affine, tt.variationName)
			if err != nil {
				t.Fatalf("NewTransformation() returned an unexpected error: %v", err)
			}

			got, ok := transformation.Apply(tt.point)

			if got != (Point{}) || ok {
				t.Errorf("Apply(%+v) = (%+v, %t), want (Point{}, false)", tt.point, got, ok)
			}
		})
	}
}

func TestUninitializedTransformation(t *testing.T) {
	var zero Transformation
	var missing *Transformation
	point := Point{X: 1, Y: 1}

	tests := []struct {
		name           string
		transformation *Transformation
	}{
		{name: "zero value", transformation: &zero},
		{name: "nil receiver", transformation: missing},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.transformation.Apply(point)

			if got != (Point{}) || ok {
				t.Errorf("Apply(%+v) = (%+v, %t), want (Point{}, false)", point, got, ok)
			}
		})
	}
}
