package render

import (
	"math"
	"testing"
)

type fixedRandom struct {
	value float64
	draws int
}

func (r *fixedRandom) Float64() float64 {
	r.draws++
	return r.value
}

func TestSelectTransformation(t *testing.T) {
	transformations := []preparedTransformation{
		{cumulativeWeight: 2},
		{cumulativeWeight: 4},
		{cumulativeWeight: 8},
	}
	tests := []struct {
		name  string
		value float64
		want  int
	}{
		{name: "zero", value: 0, want: 0},
		{name: "before first boundary", value: math.Nextafter(0.25, 0), want: 0},
		{name: "at first boundary", value: 0.25, want: 1},
		{name: "after first boundary", value: math.Nextafter(0.25, 1), want: 1},
		{name: "before second boundary", value: math.Nextafter(0.5, 0), want: 1},
		{name: "at second boundary", value: 0.5, want: 2},
		{name: "after second boundary", value: math.Nextafter(0.5, 1), want: 2},
		{name: "largest draw below one", value: math.Nextafter(1, 0), want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &fixedRandom{value: tt.value}

			got := selectTransformation(transformations, rng)

			if want := transformations[tt.want]; got != want {
				t.Errorf("selectTransformation() = %+v, want entry %d (%+v)", got, tt.want, want)
			}
			if rng.draws != 1 {
				t.Errorf("RNG draws = %d, want 1", rng.draws)
			}
		})
	}
}

func TestSelectSubnormalWeights(t *testing.T) {
	transformations, err := prepareTransformations([]TransformationSpec{
		{Name: "linear", Weight: math.SmallestNonzeroFloat64},
		{Name: "sinusoidal", Weight: math.SmallestNonzeroFloat64},
	})
	if err != nil {
		t.Fatalf("prepareTransformations() failed: %v", err)
	}

	tests := []struct {
		name  string
		value float64
		want  int
	}{
		{name: "zero", value: 0, want: 0},
		{name: "previously rounded into second interval", value: 0.375, want: 0},
		{name: "before boundary", value: math.Nextafter(0.5, 0), want: 0},
		{name: "at boundary", value: 0.5, want: 1},
		{name: "inside second interval", value: 0.75, want: 1},
		{name: "largest draw below one", value: math.Nextafter(1, 0), want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &fixedRandom{value: tt.value}

			got := selectTransformation(transformations, rng)

			if got != transformations[tt.want] {
				t.Errorf("selectTransformation() for draw %g = %+v, want entry %d", tt.value, got, tt.want)
			}
			if rng.draws != 1 {
				t.Errorf("RNG draws = %d, want 1", rng.draws)
			}
		})
	}
}

func TestSelectSingleTransformation(t *testing.T) {
	tests := []struct {
		name        string
		totalWeight float64
		value       float64
	}{
		{name: "ordinary weight", totalWeight: 1, value: 0.75},
		{name: "target rounds to total", totalWeight: 0x1p-1022, value: math.Nextafter(1, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transformations := []preparedTransformation{{cumulativeWeight: tt.totalWeight}}
			rng := &fixedRandom{value: tt.value}

			got := selectTransformation(transformations, rng)

			if got != transformations[0] {
				t.Errorf("selectTransformation() = %+v, want the only transformation (%+v)", got, transformations[0])
			}
			if rng.draws != 1 {
				t.Errorf("RNG draws = %d, want 1", rng.draws)
			}
		})
	}
}
