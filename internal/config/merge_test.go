package config

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestMergeEmptyLayer(t *testing.T) {
	base, want := defaults(), defaults()

	got := merge(base, Overrides{})

	if !reflect.DeepEqual(got, want) {
		t.Errorf("merge() with an empty layer = %+v, want %+v", got, want)
	}
}

func TestMergeScalars(t *testing.T) {
	base := defaults()
	layer := Overrides{
		Width:              new(640),
		Height:             new(360),
		Threads:            new(4),
		Symmetry:           new(3),
		Iterations:         new(int64(9000)),
		Seed:               new(uint64(17)),
		BufferBudgetBytes:  new(uint64(1 << 20)),
		Gamma:              new(1.5),
		ViewportHalfExtent: new(2.0),
		Output:             new("cover.png"),
	}
	want := layer
	want.Functions, want.AffineParams = base.Functions, base.AffineParams

	got := merge(base, layer)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("merge() with all scalars overridden = %+v, want %+v", got, want)
	}
}

func TestMergePrecedence(t *testing.T) {
	base := defaults()
	first := Overrides{Width: new(800), Height: new(600), Seed: new(uint64(42)), Output: new("cover.png")}
	last := Overrides{Width: new(0), Seed: new(uint64(5)), Output: new("")}

	got := merge(merge(base, first), last)

	if *got.Width != 0 || *got.Height != 600 || *got.Seed != 5 || *got.Output != "" {
		t.Errorf("merged width, height, seed, output = %d, %d, %d, %q, want 0, 600, 5, empty",
			*got.Width, *got.Height, *got.Seed, *got.Output)
	}
}

func TestMergeReplacesListsIndependently(t *testing.T) {
	base := defaults()
	functions := []FunctionSpec{{Name: "swirl", Weight: 2}}
	rows := [][]float64{{1, 2, 3, 4, 5, 6}}
	tests := []struct {
		name          string
		layer         Overrides
		wantFunctions []FunctionSpec
		wantAffines   [][]float64
	}{
		{
			name:          "functions only",
			layer:         Overrides{Functions: functions},
			wantFunctions: functions,
			wantAffines:   base.AffineParams,
		},
		{
			name:          "affines only",
			layer:         Overrides{AffineParams: rows},
			wantFunctions: base.Functions,
			wantAffines:   rows,
		},
		{
			name:          "explicitly empty functions",
			layer:         Overrides{Functions: []FunctionSpec{}},
			wantFunctions: []FunctionSpec{},
			wantAffines:   base.AffineParams,
		},
		{
			name:          "explicitly empty affines",
			layer:         Overrides{AffineParams: [][]float64{}},
			wantFunctions: base.Functions,
			wantAffines:   [][]float64{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := merge(base, tt.layer)

			if !reflect.DeepEqual(got.Functions, tt.wantFunctions) {
				t.Errorf("merged functions = %#v, want %#v", got.Functions, tt.wantFunctions)
			}
			if !reflect.DeepEqual(got.AffineParams, tt.wantAffines) {
				t.Errorf("merged affines = %#v, want %#v", got.AffineParams, tt.wantAffines)
			}
		})
	}
}

func TestMergeLeavesInputsUnchanged(t *testing.T) {
	makeLayer := func() Overrides {
		return Overrides{
			Width:        new(640),
			Functions:    []FunctionSpec{{Name: "unknown"}},
			AffineParams: [][]float64{{1, 2, 3}},
		}
	}
	base, originalBase := defaults(), defaults()
	layer, originalLayer := makeLayer(), makeLayer()

	got := merge(base, layer)

	if !reflect.DeepEqual(base, originalBase) {
		t.Errorf("merge() changed base to %+v, want %+v", base, originalBase)
	}
	if !reflect.DeepEqual(layer, originalLayer) {
		t.Errorf("merge() changed layer to %+v, want %+v", layer, originalLayer)
	}
	if !reflect.DeepEqual(got.Functions, originalLayer.Functions) ||
		!reflect.DeepEqual(got.AffineParams, originalLayer.AffineParams) {
		t.Errorf("merge() did not carry forward the lists as supplied: %+v", got)
	}
}

func TestApplyLayerRejectsInvalidStructure(t *testing.T) {
	tests := []struct {
		name         string
		functions    []FunctionSpec
		affineParams [][]float64
		want         string
	}{
		{
			name:      "unknown variation",
			functions: []FunctionSpec{{Name: "linear"}, {Name: "spiral"}},
			want:      `functions[1]: unknown variation "spiral"`,
		},
		{
			name:      "empty variation name",
			functions: []FunctionSpec{{}},
			want:      `functions[0]: unknown variation ""`,
		},
		{
			name:         "short affine row",
			affineParams: [][]float64{{1, 2, 3, 4, 5}},
			want:         "affine-params[0]: want 6 coefficients, got 5",
		},
		{
			name:         "long affine row",
			functions:    []FunctionSpec{{Name: "swirl", Weight: 1}},
			affineParams: [][]float64{{1, 2, 3, 4, 5, 6}, {1, 2, 3, 4, 5, 6, 7}},
			want:         "affine-params[1]: want 6 coefficients, got 7",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base, originalBase := defaults(), defaults()
			layer := Overrides{Width: new(640), Functions: tt.functions, AffineParams: tt.affineParams}
			originalLayer := Overrides{
				Width:        new(640),
				Functions:    slices.Clone(layer.Functions),
				AffineParams: slices.Clone(layer.AffineParams),
			}
			for i, row := range layer.AffineParams {
				originalLayer.AffineParams[i] = slices.Clone(row)
			}

			_, err := applyLayer(base, layer)

			if err == nil || err.Error() != tt.want {
				t.Errorf("applyLayer() error = %v, want %q", err, tt.want)
			}
			if !reflect.DeepEqual(base, originalBase) {
				t.Errorf("rejected layer changed base to %+v, want %+v", base, originalBase)
			}
			if !reflect.DeepEqual(layer, originalLayer) {
				t.Errorf("rejected layer changed input layer to %+v, want %+v", layer, originalLayer)
			}
		})
	}
}

func TestApplyLayerRejectsErrorBeforeReplacement(t *testing.T) {
	first := Overrides{Functions: []FunctionSpec{{Name: "unknown"}}}
	last := Overrides{
		Functions:    []FunctionSpec{{Name: "linear", Weight: 1}},
		AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}},
	}
	base := defaults()

	_, err := applyLayer(base, first)

	if err == nil {
		t.Fatal("applyLayer() accepted an invalid layer pending replacement")
	}

	// Merging first would hide the invalid function.
	if _, err := finalize(merge(merge(base, first), last)); err != nil {
		t.Fatalf("finalize() after mechanical replacement: %v", err)
	}
}

func TestApplyLayerAllowsTemporaryListLengthMismatch(t *testing.T) {
	functions := Overrides{Functions: []FunctionSpec{{Name: "swirl", Weight: 2}}}
	affines := Overrides{AffineParams: [][]float64{{1, 2, 3, 4, 5, 6}}}
	tests := []struct {
		name        string
		first, last Overrides
	}{
		{name: "functions first", first: functions, last: affines},
		{name: "affines first", first: affines, last: functions},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, err := applyLayer(defaults(), tt.first)
			if err != nil {
				t.Fatalf("first applyLayer(): %v", err)
			}

			if _, finalizeErr := finalize(in); finalizeErr == nil || !strings.Contains(finalizeErr.Error(), "same length") {
				t.Errorf("finalize() with mismatched lists = %v, want a length error", finalizeErr)
			}

			in, err = applyLayer(in, tt.last)
			if err != nil {
				t.Fatalf("second applyLayer(): %v", err)
			}

			if _, finalizeErr := finalize(in); finalizeErr != nil {
				t.Errorf("finalize() after both layers: %v", finalizeErr)
			}
		})
	}
}
