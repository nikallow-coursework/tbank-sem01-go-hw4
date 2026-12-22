package render

import (
	"math"
	"moodcover/internal/flame"
	"slices"
	"testing"
)

type sequenceRandom struct {
	values []float64
	draws  int
}

func (r *sequenceRandom) Float64() float64 {
	value := r.values[r.draws]
	r.draws++

	return value
}

func TestRandomState(t *testing.T) {
	tests := []struct {
		name   string
		values []float64
		point  flame.Point
		color  float64
	}{
		{
			name:   "coordinate and color order",
			values: []float64{0.25, 0.75, 0.125},
			point:  flame.Point{X: -0.5, Y: 0.5},
			color:  0.125,
		},
		{
			name:   "coordinate and color bounds",
			values: []float64{0, math.Nextafter(1, 0), 0},
			point:  flame.Point{X: -1, Y: 1 - 0x1p-52},
			color:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &sequenceRandom{values: tt.values}

			point, color := randomState(rng)

			if point != tt.point || color != tt.color {
				t.Errorf("randomState() = (%+v, %g), want (%+v, %g)", point, color, tt.point, tt.color)
			}
			if rng.draws != 3 {
				t.Errorf("RNG draws = %d, want 3", rng.draws)
			}
		})
	}
}

func TestRunChaosAccumulatesColorHistory(t *testing.T) {
	draws := []float64{0.25, 0.75, 0.25, 0, 0}
	tests := []struct {
		name     string
		attempts int64
		want     cell
	}{
		{name: "initial color", attempts: 1, want: cell{hits: 1, red: 0.625, blue: 0.375}},
		{name: "successive colors", attempts: 2, want: cell{hits: 2, red: 1.1875, blue: 0.8125}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Iterations = tt.attempts
			p := requirePrepared(t, cfg)
			rng := &sequenceRandom{values: draws[:3+tt.attempts]}
			want := [16]cell{5: tt.want}

			got := runChaos(cfg.Iterations, p, rng)

			if !slices.Equal(got, want[:]) {
				t.Errorf("runChaos() = %+v, want %+v", got, want)
			}
			if rng.draws != len(rng.values) {
				t.Errorf("RNG draws = %d, want %d", rng.draws, len(rng.values))
			}
		})
	}
}

func TestRunChaosHandlesUnplottablePoints(t *testing.T) {
	tests := []struct {
		name            string
		transformations []TransformationSpec
		draws           []float64
		index           int
		want            cell
	}{
		{
			name: "invalid transformation resets point and color",
			transformations: []TransformationSpec{
				{Name: "spherical", Weight: 1},
				{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, E: 1}},
			},
			draws: []float64{0.5, 0.5, 0.25, 0, 0.25, 0.75, 0.5, 0.75},
			index: 5,
			want:  cell{hits: 1, red: 0.25, blue: 0.75},
		},
		{
			name: "off-screen result preserves point and color",
			transformations: []TransformationSpec{
				{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, C: 2, E: 1}},
				{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, C: -2, E: 1}},
			},
			draws: []float64{0.5, 0.5, 0.25, 0, 0.75},
			index: 10,
			want:  cell{hits: 1, red: 0.4375, blue: 0.5625},
		},
		{
			name: "all invalid attempts leave the histogram empty",
			transformations: []TransformationSpec{
				{Name: "spherical", Weight: 1},
			},
			draws: []float64{0.5, 0.5, 0.25, 0, 0.25, 0.75, 0.5, 0, 0.75, 0.25, 0.125},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Iterations = 2
			cfg.Transformations = tt.transformations
			p := requirePrepared(t, cfg)
			rng := &sequenceRandom{values: tt.draws}
			want := make(histogram, 16)
			want[tt.index] = tt.want

			got := runChaos(cfg.Iterations, p, rng)

			if !slices.Equal(got, want) {
				t.Errorf("runChaos() = %+v, want %+v", got, want)
			}
			if rng.draws != len(tt.draws) {
				t.Errorf("RNG draws = %d, want %d", rng.draws, len(tt.draws))
			}
		})
	}
}

func TestRunChaosAccumulatesRotatedCopies(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		point         flame.Point
		want          map[int]cell
	}{
		{
			name:   "original and three copies share a color",
			width:  4,
			height: 4,
			point:  flame.Point{X: 0.75, Y: 0.25},
			want: map[int]cell{
				1:  {hits: 1, red: 0.625, blue: 0.375},
				7:  {hits: 1, red: 0.625, blue: 0.375},
				8:  {hits: 1, red: 0.625, blue: 0.375},
				14: {hits: 1, red: 0.625, blue: 0.375},
			},
		},
		{
			name:   "off-screen original has visible copies",
			width:  4,
			height: 2,
			point:  flame.Point{Y: 1.5},
			want: map[int]cell{
				4: {hits: 1, red: 0.625, blue: 0.375},
				7: {hits: 1, red: 0.625, blue: 0.375},
			},
		},
		{
			name:   "copies at the origin accumulate in one cell",
			width:  4,
			height: 4,
			want:   map[int]cell{10: {hits: 4, red: 2.5, blue: 1.5}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Width, cfg.Height = tt.width, tt.height
			cfg.Symmetry = 4
			cfg.Iterations = 1
			cfg.Transformations[0].Affine = flame.Affine{C: tt.point.X, F: tt.point.Y}
			p := requirePrepared(t, cfg)
			rng := &sequenceRandom{values: []float64{0.5, 0.5, 0.25, 0}}

			want := make(histogram, tt.width*tt.height)
			for i, c := range tt.want {
				want[i] = c
			}

			got := runChaos(cfg.Iterations, p, rng)

			if !slices.Equal(got, want) {
				t.Errorf("runChaos() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestRunChaosSymmetryPreservesChain(t *testing.T) {
	cfg := validConfig()
	cfg.Symmetry = 2
	cfg.Iterations = 2
	cfg.Transformations = []TransformationSpec{
		{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, C: 0.5, E: 1}},
		{Name: "linear", Weight: 1, Affine: flame.Affine{A: 1, C: -0.5, E: 1}},
	}
	p := requirePrepared(t, cfg)
	rng := &sequenceRandom{values: []float64{0.5625, 0.625, 0.25, 0, 0.75}}

	// The second transform reverses the first, returning the chain to its initial point.
	want := [16]cell{
		6: {hits: 1, red: 0.4375, blue: 0.5625},
		7: {hits: 1, red: 0.875, blue: 0.125},
		8: {hits: 1, red: 0.875, blue: 0.125},
		9: {hits: 1, red: 0.4375, blue: 0.5625},
	}

	got := runChaos(cfg.Iterations, p, rng)

	if !slices.Equal(got, want[:]) {
		t.Errorf("runChaos() = %+v, want %+v", got, want)
	}
	if rng.draws != len(rng.values) {
		t.Errorf("RNG draws = %d, want %d", rng.draws, len(rng.values))
	}
}
