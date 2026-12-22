// Package render generates fractal flame images from mathematical transformations.
package render

import "moodcover/internal/flame"

// Config contains the computational parameters of a fractal flame render.
// The caller must not modify its slices while rendering is in progress.
type Config struct {
	Width, Height, Threads, Symmetry int
	Iterations                       int64
	Seed, BufferBudgetBytes          uint64
	Gamma, ViewportHalfExtent        float64
	Transformations                  []TransformationSpec
	Palette                          []flame.RGB
}

// TransformationSpec describes an affine map, a named variation,
// and its relative probability of selection.
type TransformationSpec struct {
	Name   string
	Weight float64
	Affine flame.Affine
}
