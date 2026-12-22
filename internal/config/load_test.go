package config

import (
	"errors"
	"io/fs"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestLoadAllFields(t *testing.T) {
	const input = `{
		"width":640,
		"height":360,
		"threads":4,
		"symmetry":3,
		"iterations":5000000000,
		"seed":9223372036854775817,
		"buffer_budget_bytes":4294967296,
		"gamma":1.5,
		"viewport_half_extent":2.75,
		"output":"cover.png",
		"palette":"cold",
		"functions":[{"name":"swirl","weight":2.5},{"name":"linear","weight":0.25}],
		"affine_params":[[0.5,-2,3,4,-5,6],[7,8,0,-10,11,12]]
	}`
	cli := Overrides{
		Width:              new(640),
		Height:             new(360),
		Threads:            new(4),
		Symmetry:           new(3),
		Iterations:         new(int64(5_000_000_000)),
		Seed:               new(uint64(9223372036854775817)),
		BufferBudgetBytes:  new(uint64(1 << 32)),
		Gamma:              new(1.5),
		ViewportHalfExtent: new(2.75),
		Output:             new("cover.png"),
		Palette:            new("cold"),
		Functions:          []FunctionSpec{{Name: "swirl", Weight: 2.5}, {Name: "linear", Weight: 0.25}},
		AffineParams:       [][]float64{{0.5, -2, 3, 4, -5, 6}, {7, 8, 0, -10, 11, 12}},
	}

	palette, err := paletteByName("cold")
	if err != nil {
		t.Fatalf("paletteByName(cold): %v", err)
	}

	want := Config{
		Render: render.Config{
			Width: 640, Height: 360, Threads: 4, Symmetry: 3,
			Iterations: 5_000_000_000, Seed: 9223372036854775817, BufferBudgetBytes: 1 << 32,
			Gamma: 1.5, ViewportHalfExtent: 2.75,
			Transformations: []render.TransformationSpec{
				{Name: "swirl", Weight: 2.5, Affine: flame.Affine{A: 0.5, B: -2, C: 3, D: 4, E: -5, F: 6}},
				{Name: "linear", Weight: 0.25, Affine: flame.Affine{A: 7, B: 8, D: -10, E: 11, F: 12}},
			},
			Palette: palette,
		},
		Output: "cover.png",
	}
	tests := []struct {
		name string
		path string
		cli  Overrides
	}{
		{name: "JSON", path: writeJSONConfig(t, input)},
		{name: "CLI", cli: cli},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(tt.path, tt.cli)
			if err != nil {
				t.Fatalf("Load(): %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Load() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestLoadJSONNullOverridesInheritDefaults(t *testing.T) {
	base, err := Load("", Overrides{})
	if err != nil {
		t.Fatalf("Load() with defaults: %v", err)
	}

	path := writeJSONConfig(t, nullJSONOverrides)

	got, err := Load(path, Overrides{})
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if !reflect.DeepEqual(got, base) {
		t.Errorf("Load() = %+v, want %+v", got, base)
	}
}

func TestLoadIncludesPathInErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
		cli   Overrides
		want  string
	}{
		{
			name:  "null affine coefficient",
			input: `{"affine_params":[[1,0,0,0,1,0],[1,0,2,null,1,0]]}`,
			cli:   Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			want:  "affine_params[1][3]: expected a number",
		},
		{
			name:  "missing function weight",
			input: `{"functions":[{"name":"linear"}]}`,
			want:  "functions[0].weight",
		},
		{
			name:  "unknown variation in JSON",
			input: `{"functions":[{"name":"unknown","weight":1}],"affine_params":[[1,0,0,0,1,0]]}`,
			cli:   Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}}},
			want:  `functions[0]: unknown variation "unknown"`,
		},
		{
			name:  "list length mismatch after combine",
			input: `{"functions":[{"name":"linear","weight":1}],"affine_params":[[1,0,0,0,1,0]]}`,
			cli:   Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}, {Name: "swirl", Weight: 2}}},
			want:  "same length",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeJSONConfig(t, tt.input)

			_, err := Load(path, tt.cli)

			if err == nil || !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load() error = %v, want %q for %q", err, tt.want, path)
			}
		})
	}
}

func TestLoadWrapsMissingFileError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	_, err := Load(path, Overrides{})

	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Load(%q) error = %v, want an error wrapping fs.ErrNotExist", path, err)
	}
}

func writeJSONConfig(t *testing.T, input string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(input), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	return path
}
