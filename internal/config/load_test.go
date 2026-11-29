package config

import (
	"errors"
	"io/fs"
	"math"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

func TestLoadScalarPrecedence(t *testing.T) {
	const partialJSON = `{"width":640,"threads":2,"output":"json.png"}`

	base, err := Load("", Overrides{})
	if err != nil {
		t.Fatalf("Load() with defaults: %v", err)
	}

	wantJSON := base
	wantJSON.Render.Width = 640
	wantJSON.Render.Threads = 2
	wantJSON.Output = "json.png"

	wantCLIOverJSON := wantJSON
	wantCLIOverJSON.Render.Width = base.Render.Width
	wantCLIOverJSON.Render.Threads = 4

	tests := []struct {
		name  string
		input string
		cli   Overrides
		want  Config
	}{
		{name: "partial JSON overrides defaults", input: partialJSON, want: wantJSON},
		{
			name:  "CLI overrides JSON including a value equal to the default",
			input: partialJSON,
			cli:   Overrides{Width: new(base.Render.Width), Threads: new(4)},
			want:  wantCLIOverJSON,
		},
		{name: "JSON null fields inherit defaults", input: nullJSONOverrides, want: base},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeJSONConfig(t, tt.input)

			got, err := Load(path, tt.cli)
			if err != nil {
				t.Fatalf("Load() error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadCLIRepairsJSONListLengthMismatch(t *testing.T) {
	tests := []struct {
		name  string
		input string
		cli   Overrides
		want  []render.TransformationSpec
	}{
		{
			name: "CLI replaces affine rows and keeps JSON functions",
			input: `{
				"functions":[{"name":"swirl","weight":2}],
				"affine_params":[[1,0,0,0,1,0],[1,0,1,0,1,0]]
			}`,
			cli: Overrides{AffineParams: [][]float64{{0.5, 2, 3, 4, 5, 6}}},
			want: []render.TransformationSpec{
				{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 0.5, B: 2, C: 3, D: 4, E: 5, F: 6}},
			},
		},
		{
			name: "CLI replaces functions and keeps JSON affine rows",
			input: `{
				"functions":[{"name":"swirl","weight":2},{"name":"linear","weight":1}],
				"affine_params":[[-1,2,0,4,5,6]]
			}`,
			cli: Overrides{Functions: []FunctionSpec{{Name: "sinusoidal", Weight: 0.25}}},
			want: []render.TransformationSpec{
				{Name: "sinusoidal", Weight: 0.25, Affine: flame.Affine{A: -1, B: 2, D: 4, E: 5, F: 6}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeJSONConfig(t, tt.input)

			cfg, err := Load(path, tt.cli)
			if err != nil {
				t.Fatalf("Load() error: %v", err)
			}

			if got := cfg.Render.Transformations; !slices.Equal(got, tt.want) {
				t.Errorf("transformations = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLoadRejectsFinalListLengthMismatch(t *testing.T) {
	path := writeJSONConfig(t, `{
		"functions":[{"name":"linear","weight":1}],
		"affine_params":[[1,0,0,0,1,0]]
	}`)
	cli := Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}, {Name: "swirl", Weight: 2}}}

	_, err := Load(path, cli)

	if err == nil || !strings.Contains(err.Error(), "same length") {
		t.Errorf("Load() error = %v, want a list length error", err)
	}
}

func TestLoadDistinguishesEmptyListsFromAbsentLists(t *testing.T) {
	t.Run("both lists explicitly empty", func(t *testing.T) {
		path := writeJSONConfig(t, `{"functions":[],"affine_params":[]}`)

		cfg, err := Load(path, Overrides{})

		if err != nil || len(cfg.Render.Transformations) != 0 {
			t.Errorf("Load() = (%+v, %v), want no transformations", cfg.Render.Transformations, err)
		}
	})
	for _, input := range []string{`{"functions":[]}`, `{"affine_params":[]}`} {
		t.Run(input, func(t *testing.T) {
			path := writeJSONConfig(t, input)

			_, err := Load(path, Overrides{})

			if err == nil || !strings.Contains(err.Error(), "same length") {
				t.Errorf("Load() error = %v, want a list length error", err)
			}
		})
	}
}

func TestLoadRejectsInvalidJSONBeforeCLIReplacement(t *testing.T) {
	tests := []struct {
		name  string
		input string
		cli   Overrides
		want  string
	}{
		{
			name:  "unknown variation",
			input: `{"functions":[{"name":"unknown","weight":1}],"affine_params":[[1,0,0,0,1,0]]}`,
			cli:   Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}}},
			want:  `functions[0]: unknown variation "unknown"`,
		},
		{
			name:  "unknown palette",
			input: `{"palette":"unknown"}`,
			cli:   Overrides{Palette: new("warm")},
			want:  `unknown palette "unknown"`,
		},
		{
			name:  "empty palette",
			input: `{"palette":""}`,
			cli:   Overrides{Palette: new("warm")},
			want:  `unknown palette ""`,
		},
		{
			name:  "unknown preset",
			input: `{"preset":"unknown"}`,
			cli:   Overrides{Preset: new("chill")},
			want:  `unknown preset "unknown"`,
		},
		{
			name:  "empty preset",
			input: `{"preset":""}`,
			cli:   Overrides{Preset: new("chill")},
			want:  `unknown preset ""`,
		},
		{
			name:  "short affine row",
			input: `{"functions":[{"name":"linear","weight":1}],"affine_params":[[1,0,0,0,1]]}`,
			cli:   Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			want:  "affine-params[0]: want 6 coefficients",
		},
		{
			name:  "null affine coefficient",
			input: `{"affine_params":[[1,0,0,0,1,0],[1,0,2,null,1,0]]}`,
			cli:   Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			want:  "affine_params[1][3]: expected a number",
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

func TestLoadRejectsInvalidCLILayer(t *testing.T) {
	tests := []struct {
		name string
		cli  Overrides
		want string
	}{
		{"unknown variation", Overrides{Functions: []FunctionSpec{{Name: "unknown", Weight: 1}}}, "unknown variation"},
		{"long affine row", Overrides{AffineParams: [][]float64{{1, 2, 3, 4, 5, 6, 7}}}, "6 coefficients"},
		{"unknown palette", Overrides{Palette: new("unknown")}, `unknown palette "unknown"`},
		{"empty palette", Overrides{Palette: new("")}, `unknown palette ""`},
		{"unknown preset", Overrides{Preset: new("unknown")}, `unknown preset "unknown"`},
		{"empty preset", Overrides{Preset: new("")}, `unknown preset ""`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load("", tt.cli)

			if err == nil || !strings.Contains(err.Error(), "CLI overrides") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load() error = %v, want a CLI override error about %s", err, tt.want)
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

func TestLoadDefersWidthValidation(t *testing.T) {
	path := writeJSONConfig(t, `{"width":0}`)
	tests := []struct {
		name string
		cli  Overrides
		want int
	}{
		{name: "keeps JSON zero", want: 0},
		{name: "accepts a positive CLI replacement", cli: Overrides{Width: new(640)}, want: 640},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(path, tt.cli)
			if err != nil {
				t.Fatalf("Load() error: %v", err)
			}

			if got := cfg.Render.Width; got != tt.want {
				t.Errorf("width = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestLoadDefersRenderValidation(t *testing.T) {
	cli := Overrides{
		Gamma:        new(math.NaN()),
		Output:       new(""),
		Functions:    []FunctionSpec{{Name: "linear", Weight: 0}},
		AffineParams: [][]float64{{1, 0, 0, 0, 1, math.Inf(1)}},
	}

	cfg, err := Load("", cli)
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}

	if !math.IsNaN(cfg.Render.Gamma) || cfg.Output != "" {
		t.Errorf("gamma, output = %g, %q, want NaN, empty", cfg.Render.Gamma, cfg.Output)
	}
	if got := cfg.Render.Transformations; len(got) != 1 || got[0].Weight != 0 || !math.IsInf(got[0].Affine.F, 1) {
		t.Errorf("transformations = %+v, want one with zero weight and +Inf coefficient F", got)
	}
}

func TestLoadOwnsResult(t *testing.T) {
	cli := Overrides{
		Width:        new(640),
		Palette:      new("neon"),
		Functions:    []FunctionSpec{{Name: "swirl", Weight: 2}},
		AffineParams: [][]float64{{1, 0, 1, 0, 1, 0}},
	}
	wantTransformations := []render.TransformationSpec{
		{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 1, C: 1, E: 1}},
	}

	first, err := Load("", cli)
	if err != nil {
		t.Fatalf("first Load(): %v", err)
	}
	second, err := Load("", cli)
	if err != nil {
		t.Fatalf("second Load(): %v", err)
	}
	if len(first.Render.Palette) == 0 || len(second.Render.Palette) == 0 || len(first.Render.Transformations) == 0 {
		t.Fatal("Load() omitted the palette or transformations")
	}
	wantColor := second.Render.Palette[0]

	first.Render.Palette[0] = flame.RGB{G: 0.5}
	first.Render.Transformations[0] = render.TransformationSpec{}
	if *cli.Width != 640 || cli.Functions[0].Name != "swirl" || cli.AffineParams[0][2] != 1 {
		t.Errorf("Load or mutation of the first result changed the input overrides: %+v", cli)
	}
	*cli.Width = 0
	cli.Functions[0] = FunctionSpec{}
	cli.AffineParams[0][2] = 99

	if got := second.Render.Width; got != 640 {
		t.Errorf("width after CLI mutation = %d, want 640", got)
	}
	if got := second.Render.Transformations; !slices.Equal(got, wantTransformations) {
		t.Errorf("second result transformations = %+v, want %+v", got, wantTransformations)
	}
	if got := second.Render.Palette[0]; got != wantColor {
		t.Errorf("second result palette color = %+v, want %+v", got, wantColor)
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
