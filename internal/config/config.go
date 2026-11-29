// Package config combines layers of application configuration.
package config

import (
	"bytes"
	"fmt"
	"moodcover/internal/render"
	"os"
)

// Config holds the rendering parameters and output path for the application.
type Config struct {
	Render render.Config
	Output string
}

// FunctionSpec describes a named variation and its relative selection weight.
type FunctionSpec struct {
	Name   string  `json:"name"`
	Weight float64 `json:"weight"`
}

// Overrides holds explicitly supplied values. Nil fields are absent, while
// non-nil pointers and slices can explicitly supply zero values and empty lists.
type Overrides struct {
	Width              *int     `json:"width"`
	Height             *int     `json:"height"`
	Threads            *int     `json:"threads"`
	Symmetry           *int     `json:"symmetry"`
	Iterations         *int64   `json:"iterations"`
	Seed               *uint64  `json:"seed"`
	BufferBudgetBytes  *uint64  `json:"buffer_budget_bytes"`
	Gamma              *float64 `json:"gamma"`
	ViewportHalfExtent *float64 `json:"viewport_half_extent"`
	Output             *string  `json:"output"`
	Palette            *string  `json:"palette"`
	Preset             *string  `json:"preset"`

	Functions    []FunctionSpec `json:"functions"`
	AffineParams [][]float64    `json:"affine_params"`
}

// Load combines defaults, an optional JSON file and CLI overrides.
func Load(path string, cli Overrides) (Config, error) {
	in := defaults()

	if path != "" {
		data, err := os.ReadFile(path) // #nosec G304 -- The caller chooses the local JSON configuration file.
		if err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}

		layer, err := decodeJSON(bytes.NewReader(data))
		if err != nil {
			return Config{}, fmt.Errorf("decode config %q: %w", path, err)
		}

		in, err = applyLayer(in, layer)
		if err != nil {
			return Config{}, fmt.Errorf("apply config %q: %w", path, err)
		}
	}

	in, err := applyLayer(in, cli)
	if err != nil {
		return Config{}, fmt.Errorf("apply CLI overrides: %w", err)
	}

	cfg, err := finalize(in)
	if err != nil && path != "" {
		return Config{}, fmt.Errorf("combine config %q with overrides: %w", path, err)
	}

	return cfg, err
}
