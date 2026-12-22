package render

import (
	"math"
	"moodcover/internal/flame"
	"reflect"
	"strings"
	"testing"
)

func TestPrepareTransformationsPreservesOrder(t *testing.T) {
	specs := []TransformationSpec{
		{Name: "linear", Weight: 2, Affine: flame.Affine{A: 1, C: 1, E: 1}},
		{Name: "linear", Weight: 3, Affine: flame.Affine{A: 1, E: 1, F: 2}},
		{Name: "linear", Weight: 5, Affine: flame.Affine{A: -1, E: 1}},
		{Name: "horseshoe", Weight: 4, Affine: flame.Affine{A: 1, C: 1, E: 1, F: 3}},
	}
	point := flame.Point{X: 2, Y: 1}
	wantTransformations := []struct {
		weight, colorIndex float64
		point              flame.Point
	}{
		{weight: 2, colorIndex: 0, point: flame.Point{X: 3, Y: 1}},
		{weight: 5, colorIndex: 1.0 / 3, point: flame.Point{X: 2, Y: 3}},
		{weight: 10, colorIndex: 2.0 / 3, point: flame.Point{X: -2, Y: 1}},
		{weight: 14, colorIndex: 1, point: flame.Point{X: -1.4, Y: 4.8}},
	}

	got, err := prepareTransformations(specs)
	if err != nil {
		t.Fatalf("prepareTransformations(): %v", err)
	}
	if len(got) != len(wantTransformations) {
		t.Fatalf("prepared %d transformations, want %d", len(got), len(wantTransformations))
	}

	for i, want := range wantTransformations {
		entry := got[i]
		const tolerance = 1e-14
		if entry.cumulativeWeight != want.weight || !(math.Abs(entry.colorIndex-want.colorIndex) <= tolerance) {
			t.Errorf("transformation %d has cumulative weight %g and color index %g, want %g and %g",
				i, entry.cumulativeWeight, entry.colorIndex, want.weight, want.colorIndex)
		}

		transformed, ok := entry.transform.Apply(point)
		if !ok || !(math.Abs(transformed.X-want.point.X) <= tolerance &&
			math.Abs(transformed.Y-want.point.Y) <= tolerance) {
			t.Errorf("transformation %d applied to %+v = (%+v, %t), want (%+v, true)", i, point, transformed, ok, want.point)
		}
	}
}

func TestPrepareSingleTransformation(t *testing.T) {
	for _, tt := range []struct {
		name             string
		weight           float64
		cumulativeWeight float64
	}{
		{name: "ordinary weight", weight: 3, cumulativeWeight: 3},
		{name: "smallest positive weight", weight: math.SmallestNonzeroFloat64, cumulativeWeight: 0x1p-52},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfig()
			cfg.Transformations[0].Weight = tt.weight

			got := requirePrepared(t, cfg)

			if len(got.transformations) != 1 {
				t.Fatalf("prepared %d transformations, want 1", len(got.transformations))
			}
			entry := got.transformations[0]
			if entry.cumulativeWeight != tt.cumulativeWeight || entry.colorIndex != 0.5 {
				t.Errorf("single transformation has cumulative weight %g and color index %g, want %g and 0.5",
					entry.cumulativeWeight, entry.colorIndex, tt.cumulativeWeight)
			}
		})
	}
}

func TestPreparedOwnsItsData(t *testing.T) {
	cfg := validConfig()
	point := flame.Point{X: 0.5, Y: -0.5}
	wantColor := flame.RGB{R: 0.5, B: 0.5}

	got := requirePrepared(t, cfg)

	if original := validConfig(); !reflect.DeepEqual(cfg, original) {
		t.Fatalf("prepare changed the input config to %+v, want %+v", cfg, original)
	}

	cfg.Transformations[0].Weight = 99
	cfg.Transformations[0].Name = "swirl"
	cfg.Transformations[0].Affine.C = 3
	cfg.Palette[0] = flame.RGB{G: 1}

	entry := got.transformations[0]
	if entry.cumulativeWeight != 1 || entry.colorIndex != 0.5 {
		t.Errorf("single transformation has cumulative weight %g and color index %g, want 1 and 0.5",
			entry.cumulativeWeight, entry.colorIndex)
	}
	if transformed, ok := entry.transform.Apply(point); transformed != point || !ok {
		t.Errorf("prepared transformation applied to %+v = (%+v, %t), want (%+v, true)", point, transformed, ok, point)
	}
	if color, ok := got.palette.Sample(0.5); color != wantColor || !ok {
		t.Errorf("prepared palette sampled at 0.5 = (%+v, %t), want (%+v, true)", color, ok, wantColor)
	}
}

func TestPrepareTransformationsRejectsInvalidWeights(t *testing.T) {
	const (
		invalidWeight = "must be finite and positive"
		invalidSum    = "must yield a finite and strictly increasing cumulative weight"
	)
	tests := []struct {
		name          string
		first, second float64
		want          string
	}{
		{name: "zero", first: 1, second: 0, want: invalidWeight},
		{name: "negative", first: 1, second: -1, want: invalidWeight},
		{name: "NaN", first: 1, second: math.NaN(), want: invalidWeight},
		{name: "positive infinity", first: 1, second: math.Inf(1), want: invalidWeight},
		{name: "negative infinity", first: 1, second: math.Inf(-1), want: invalidWeight},
		{name: "overflowing sum", first: math.MaxFloat64, second: math.MaxFloat64, want: invalidSum},
		{name: "rounded away interval", first: 1e20, second: 1, want: invalidSum},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			specs := []TransformationSpec{
				{Name: "linear", Weight: tt.first},
				{Name: "linear", Weight: tt.second},
			}

			got, err := prepareTransformations(specs)

			if got != nil || err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("prepareTransformations() = (%v, %v), want nil and a weight error containing %q", got, err, tt.want)
			}
		})
	}
}
