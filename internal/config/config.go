// Package config combines layers of application configuration.
package config

import "moodcover/internal/render"

// Config holds the rendering parameters and output path for the application.
type Config struct {
	Render render.Config
	Output string
}

// FunctionSpec describes a named variation and its relative selection weight.
type FunctionSpec struct {
	Name   string
	Weight float64
}

// Overrides holds explicitly supplied values. Nil fields are absent, while
// non-nil pointers and slices can explicitly supply zero values and empty lists.
type Overrides struct {
	Width, Height, Threads, Symmetry *int
	Iterations                       *int64
	Seed, BufferBudgetBytes          *uint64
	Gamma, ViewportHalfExtent        *float64
	Output                           *string

	Functions    []FunctionSpec
	AffineParams [][]float64
}
