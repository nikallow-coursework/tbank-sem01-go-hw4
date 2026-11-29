package config

import (
	"errors"
	"fmt"
	"io/fs"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestLoadScalarPrecedence(t *testing.T) {
	const partialJSON = `{"width":640,"threads":2,"output":"json.png"}`

	base := finalizedDefaults(t)

	wantCLI := base
	wantCLI.Render.Width = 800
	wantCLI.Output = "cli.png"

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
		{name: "no file or CLI overrides", want: base},
		{
			name: "CLI without a file",
			cli:  Overrides{Width: new(800), Output: new("cli.png")},
			want: wantCLI,
		},
		{name: "empty JSON object", input: "{}", want: base},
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
			var path string
			if tt.input != "" {
				path = writeJSONConfig(t, tt.input)
			}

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

func TestLoadRejectsInvalidJSONBeforeCLIReplacement(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		cli    Overrides
		stage  string
		detail string
	}{
		{
			name:   "unknown variation",
			input:  `{"functions":[{"name":"unknown","weight":1}]}`,
			cli:    Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}}},
			stage:  "apply config",
			detail: `functions[0]: unknown variation "unknown"`,
		},
		{
			name:   "short affine row",
			input:  `{"affine_params":[[1,0,0,0,1]]}`,
			cli:    Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			stage:  "apply config",
			detail: "affine-params[0]: want 6 coefficients",
		},
		{
			name:   "null affine coefficient",
			input:  `{"affine_params":[[1,0,null,0,1,0]]}`,
			cli:    Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			stage:  "decode config",
			detail: "affine_params[0][2]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeJSONConfig(t, tt.input)
			wantContext := fmt.Sprintf("%s %q", tt.stage, path)

			_, err := Load(path, tt.cli)

			if err == nil || !strings.Contains(err.Error(), wantContext) || !strings.Contains(err.Error(), tt.detail) {
				t.Errorf("Load() error = %v, want %q and %q", err, wantContext, tt.detail)
			}
		})
	}
}

func TestLoadRejectsInvalidCLILayer(t *testing.T) {
	path := writeJSONConfig(t, "{}")
	cli := Overrides{Functions: []FunctionSpec{{Name: "unknown", Weight: 1}}}
	want := `apply CLI overrides: functions[0]: unknown variation "unknown"`

	_, err := Load(path, cli)

	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("Load() error = %v, want %q", err, want)
	}
}

func TestLoadFileErrors(t *testing.T) {
	dir := t.TempDir()

	t.Run("missing file", func(t *testing.T) {
		path := filepath.Join(dir, "missing.json")

		_, err := Load(path, Overrides{})

		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Load(%q) error = %v, want an error wrapping fs.ErrNotExist", path, err)
		}
	})

	t.Run("directory", func(t *testing.T) {
		_, err := Load(dir, Overrides{})

		if err == nil || !strings.Contains(err.Error(), "read config") {
			t.Errorf("Load(%q) error = %v, want a config read error", dir, err)
		}
	})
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

func TestLoadOwnsCLIValues(t *testing.T) {
	cli := Overrides{
		Width:        new(640),
		Functions:    []FunctionSpec{{Name: "swirl", Weight: 2}},
		AffineParams: [][]float64{{1, 0, 1, 0, 1, 0}},
	}
	wantTransformations := []render.TransformationSpec{
		{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 1, C: 1, E: 1}},
	}

	cfg, err := Load("", cli)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	*cli.Width = 0
	cli.Functions[0] = FunctionSpec{}
	cli.AffineParams[0][2] = 99

	if got := cfg.Render.Width; got != 640 {
		t.Errorf("width after CLI mutation = %d, want 640", got)
	}
	if got := cfg.Render.Transformations; !slices.Equal(got, wantTransformations) {
		t.Errorf("transformations after CLI mutation = %+v, want %+v", got, wantTransformations)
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

func finalizedDefaults(t *testing.T) Config {
	t.Helper()

	cfg, err := finalize(defaults())
	if err != nil {
		t.Fatalf("finalize(defaults()) error: %v", err)
	}

	return cfg
}
