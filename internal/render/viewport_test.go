package render

import (
	"math"
	"moodcover/internal/flame"
	"testing"
)

func TestViewportIndex(t *testing.T) {
	v := requireViewport(t, 6, 4, 1.5)
	tests := []struct {
		name  string
		point flame.Point
		want  int
		ok    bool
	}{
		{name: "center", want: 15, ok: true},
		{name: "included top left", point: flame.Point{X: -2.25, Y: 1.5}, ok: true},
		{name: "positive coordinates", point: flame.Point{X: 0.75, Y: 0.75}, want: 10, ok: true},
		{name: "negative coordinates", point: flame.Point{X: -0.75, Y: -0.75}, want: 20, ok: true},
		{name: "excluded right edge", point: flame.Point{X: 2.25}},
		{name: "excluded bottom edge", point: flame.Point{Y: -1.5}},
		{name: "left of viewport", point: flame.Point{X: math.Nextafter(-2.25, math.Inf(-1))}},
		{name: "above viewport", point: flame.Point{Y: math.Nextafter(1.5, math.Inf(1))}},
		{
			name: "just inside top left",
			point: flame.Point{
				X: math.Nextafter(-2.25, 0),
				Y: math.Nextafter(1.5, 0),
			},
			ok: true,
		},
		{name: "NaN X", point: flame.Point{X: math.NaN()}},
		{name: "NaN Y", point: flame.Point{Y: math.NaN()}},
		{name: "positive infinite X", point: flame.Point{X: math.Inf(1)}},
		{name: "positive infinite Y", point: flame.Point{Y: math.Inf(1)}},
		{name: "negative infinite X", point: flame.Point{X: math.Inf(-1)}},
		{name: "negative infinite Y", point: flame.Point{Y: math.Inf(-1)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertViewportIndex(t, v, tt.point, tt.want, tt.ok)
		})
	}
}

func TestViewportAspectRatioAndScale(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		extent        float64
		point         flame.Point
		want          int
	}{
		{name: "landscape", width: 6, height: 4, extent: 1.5, point: flame.Point{X: 0.75, Y: 0.75}, want: 10},
		{name: "portrait", width: 4, height: 6, extent: 1.5, point: flame.Point{X: 0.75, Y: 0.75}, want: 11},
		{name: "portrait top left", width: 4, height: 6, extent: 1.5, point: flame.Point{X: -1.5, Y: 2.25}},
		{name: "double resolution", width: 12, height: 8, extent: 1.5, point: flame.Point{X: 0.75, Y: 0.75}, want: 32},
		{name: "same top left at double resolution", width: 12, height: 8, extent: 1.5, point: flame.Point{X: -2.25, Y: 1.5}},
		{name: "small extent", width: 4, height: 4, extent: 0.75, point: flame.Point{X: 0.5, Y: 0.5}, want: 3},
		{name: "large extent", width: 4, height: 4, extent: 3, point: flame.Point{X: 0.5, Y: 0.5}, want: 6},
		{name: "single pixel", width: 1, height: 1, extent: 1.5, point: flame.Point{X: 1, Y: -1}},
		{name: "smallest extent", width: 4, height: 4, extent: math.SmallestNonzeroFloat64, want: 10},
		{
			name: "largest extent", width: 4, height: 4, extent: math.MaxFloat64,
			point: flame.Point{X: math.MaxFloat64 / 2, Y: math.MaxFloat64 / 2}, want: 7,
		},
		{
			name: "representable scaled extent", width: 4, height: 2, extent: math.MaxFloat64 / 2,
			point: flame.Point{X: math.MaxFloat64 / 2, Y: math.MaxFloat64 / 4}, want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := requireViewport(t, tt.width, tt.height, tt.extent)

			assertViewportIndex(t, v, tt.point, tt.want, true)
		})
	}
}

func TestViewportIndexNearExclusiveEdges(t *testing.T) {
	v := requireViewport(t, 4, 4, 1)
	oneStepInside := math.Nextafter(1, 0)
	twoStepsInside := math.Nextafter(oneStepInside, 0)

	assertViewportIndex(t, v, flame.Point{X: oneStepInside}, 0, false)
	assertViewportIndex(t, v, flame.Point{Y: -oneStepInside}, 0, false)
	assertViewportIndex(t, v, flame.Point{X: twoStepsInside}, 11, true)
	assertViewportIndex(t, v, flame.Point{Y: -twoStepsInside}, 14, true)
}

func TestViewportIndexNearLargestWidth(t *testing.T) {
	if math.MaxInt <= 1<<53 {
		t.Skip("requires an int wider than float64's exact integer range")
	}

	v := requireViewport(t, math.MaxInt, 1, 1)
	oneStepInside := math.Nextafter(1<<63, 0)
	twoStepsInside := math.Nextafter(oneStepInside, 0)

	assertViewportIndex(t, v, flame.Point{X: oneStepInside}, 0, false)
	assertViewportIndex(t, v, flame.Point{X: twoStepsInside}, math.MaxInt-1023, true)
}

func TestNewViewportRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		extent        float64
	}{
		{name: "zero width", width: 0, height: 2, extent: 1},
		{name: "negative width", width: -1, height: 2, extent: 1},
		{name: "zero height", width: 2, height: 0, extent: 1},
		{name: "negative height", width: 2, height: -1, extent: 1},
		{name: "pixel count overflow", width: math.MaxInt, height: 2, extent: 1},
		{name: "zero extent", width: 2, height: 2, extent: 0},
		{name: "negative extent", width: 2, height: 2, extent: -1},
		{name: "NaN extent", width: 2, height: 2, extent: math.NaN()},
		{name: "positive infinite extent", width: 2, height: 2, extent: math.Inf(1)},
		{name: "negative infinite extent", width: 2, height: 2, extent: math.Inf(-1)},
		{name: "half-width overflow", width: 2, height: 1, extent: math.MaxFloat64},
		{name: "half-height overflow", width: 1, height: 2, extent: math.MaxFloat64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := newViewport(tt.width, tt.height, tt.extent)

			if got != (viewport{}) || err == nil {
				t.Errorf("newViewport(%d, %d, %g) = (%+v, %v), want (viewport{}, error)",
					tt.width, tt.height, tt.extent, got, err)
			}
		})
	}
}

func TestZeroValueViewport(t *testing.T) {
	var v viewport

	assertViewportIndex(t, v, flame.Point{}, 0, false)
}

func requireViewport(t *testing.T, w, h int, extent float64) viewport {
	t.Helper()

	v, err := newViewport(w, h, extent)
	if err != nil {
		t.Fatalf("newViewport(%d, %d, %g): %v", w, h, extent, err)
	}

	return v
}

func assertViewportIndex(t *testing.T, v viewport, p flame.Point, want int, wantOK bool) {
	t.Helper()

	got, ok := v.index(p)

	if got != want || ok != wantOK {
		t.Errorf("index(%+v) = (%d, %t), want (%d, %t)", p, got, ok, want, wantOK)
	}
}
