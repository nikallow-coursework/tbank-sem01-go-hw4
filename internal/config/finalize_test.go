package config

import (
	"math"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestFinalizeRequiresEveryField(t *testing.T) {
	tests := []struct {
		field string
		unset func(*Overrides)
	}{
		{field: "width", unset: func(in *Overrides) { in.Width = nil }},
		{field: "height", unset: func(in *Overrides) { in.Height = nil }},
		{field: "threads", unset: func(in *Overrides) { in.Threads = nil }},
		{field: "symmetry", unset: func(in *Overrides) { in.Symmetry = nil }},
		{field: "iterations", unset: func(in *Overrides) { in.Iterations = nil }},
		{field: "seed", unset: func(in *Overrides) { in.Seed = nil }},
		{field: "buffer-budget-bytes", unset: func(in *Overrides) { in.BufferBudgetBytes = nil }},
		{field: "gamma", unset: func(in *Overrides) { in.Gamma = nil }},
		{field: "viewport-half-extent", unset: func(in *Overrides) { in.ViewportHalfExtent = nil }},
		{field: "output", unset: func(in *Overrides) { in.Output = nil }},
		{field: "functions", unset: func(in *Overrides) { in.Functions = nil }},
		{field: "affine-params", unset: func(in *Overrides) { in.AffineParams = nil }},
	}

	for _, tt := range tests {
		t.Run(tt.field, func(t *testing.T) {
			in := defaults()
			tt.unset(&in)
			want := "missing " + tt.field

			_, err := finalize(in)

			if err == nil || err.Error() != want {
				t.Errorf("finalize() error = %v, want %q", err, want)
			}
		})
	}
}

func TestFinalizeRejectsMalformedAffineRow(t *testing.T) {
	in := defaults()
	in.AffineParams[1] = nil
	want := "affine-params[1]: want 6 coefficients, got 0"

	_, err := finalize(in)

	if err == nil || err.Error() != want {
		t.Errorf("finalize() error = %v, want %q", err, want)
	}
}

func TestFinalizePairsTransformationsByIndex(t *testing.T) {
	in := defaults()
	in.Functions = []FunctionSpec{{Name: "swirl", Weight: 2}, {Name: "horseshoe", Weight: 0.8}}
	in.AffineParams = [][]float64{{1, 2, 3, 4, 5, 6}, {-1, -2, -3, -4, -5, -6}}
	want := []render.TransformationSpec{
		{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 1, B: 2, C: 3, D: 4, E: 5, F: 6}},
		{Name: "horseshoe", Weight: 0.8, Affine: flame.Affine{A: -1, B: -2, C: -3, D: -4, E: -5, F: -6}},
	}

	cfg, err := finalize(in)
	if err != nil {
		t.Fatalf("finalize(): %v", err)
	}

	if got := cfg.Render.Transformations; !slices.Equal(got, want) {
		t.Errorf("transformations = %+v, want %+v", got, want)
	}
}

func TestFinalizeWithExplicitlyEmptyLists(t *testing.T) {
	in := defaults()
	in.Functions = []FunctionSpec{}
	in.AffineParams = [][]float64{}

	cfg, err := finalize(in)
	if err != nil {
		t.Fatalf("finalize(): %v", err)
	}

	if got := cfg.Render.Transformations; len(got) != 0 {
		t.Errorf("transformations = %+v, want an empty list", got)
	}

	if _, err := render.Render(cfg.Render); err == nil || !strings.Contains(err.Error(), "transformations must not be empty") {
		t.Errorf("render.Render() error = %v, want an error about empty transformations", err)
	}
}

func TestFinalizePreservesValuesForRenderValidation(t *testing.T) {
	layer := Overrides{
		Width:        new(0),
		Gamma:        new(math.NaN()),
		Output:       new(""),
		Functions:    []FunctionSpec{{Name: "linear", Weight: 0}},
		AffineParams: [][]float64{{1, 0, 0, 0, 1, math.Inf(1)}},
	}

	in, err := applyLayer(defaults(), layer)
	if err != nil {
		t.Fatalf("applyLayer(): %v", err)
	}

	cfg, err := finalize(in)
	if err != nil {
		t.Fatalf("finalize(): %v", err)
	}

	if cfg.Render.Width != 0 || !math.IsNaN(cfg.Render.Gamma) || cfg.Output != "" {
		t.Errorf("width, gamma, output = %d, %g, %q, want 0, NaN, empty", cfg.Render.Width, cfg.Render.Gamma, cfg.Output)
	}
	if got := cfg.Render.Transformations; len(got) != 1 || got[0].Weight != 0 || !math.IsInf(got[0].Affine.F, 1) {
		t.Errorf("transformations = %+v, want one with zero weight and +Inf coefficient F", got)
	}

	if _, err := render.Render(cfg.Render); err == nil || !strings.Contains(err.Error(), "dimensions must be positive") {
		t.Errorf("render.Render() error = %v, want a dimensions error", err)
	}
}

func TestFinalizeOwnsValuesFromOverrides(t *testing.T) {
	in := defaults()
	cfg, err := finalize(in)
	if err != nil {
		t.Fatalf("finalize(): %v", err)
	}
	want := cfg
	want.Render.Transformations = slices.Clone(cfg.Render.Transformations)

	*in.Width, *in.Height, *in.Threads, *in.Symmetry = 0, 0, 0, 0
	*in.Iterations, *in.Seed, *in.BufferBudgetBytes = 0, 0, 0
	*in.Gamma, *in.ViewportHalfExtent, *in.Output = 0, 0, ""
	in.Functions[0] = FunctionSpec{}
	in.AffineParams[0][0] = 100
	in.AffineParams[1] = nil

	if !reflect.DeepEqual(cfg, want) {
		t.Errorf("mutating input changed config to %+v, want %+v", cfg, want)
	}
}

func TestFinalizeOwnsPaletteAndTransformationsEachTime(t *testing.T) {
	in := defaults()
	first, err := finalize(in)
	if err != nil {
		t.Fatalf("first finalize(): %v", err)
	}

	second, err := finalize(in)
	if err != nil {
		t.Fatalf("second finalize(): %v", err)
	}
	wantTransformation := second.Render.Transformations[0]
	wantColor := second.Render.Palette[0]

	first.Render.Transformations[0] = render.TransformationSpec{}
	first.Render.Palette[0] = flame.RGB{}

	if got := second.Render.Transformations[0]; got != wantTransformation {
		t.Errorf("changing the first result affected the second transformation list: got %+v, want %+v", got, wantTransformation)
	}
	if got := second.Render.Palette[0]; got != wantColor {
		t.Errorf("changing the first result affected the second palette: got %+v, want %+v", got, wantColor)
	}
}
