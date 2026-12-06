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

func TestResolveScalarPrecedence(t *testing.T) {
	file := Overrides{
		Width:   new(640),
		Threads: new(2),
		Output:  new("json.png"),
	}

	base, err := resolve(Overrides{}, Overrides{})
	if err != nil {
		t.Fatalf("resolve() with defaults: %v", err)
	}

	wantFile := base
	wantFile.Render.Width = 640
	wantFile.Render.Threads = 2
	wantFile.Output = "json.png"

	wantCLIOverFile := wantFile
	wantCLIOverFile.Render.Width = base.Render.Width
	wantCLIOverFile.Render.Threads = 4

	tests := []struct {
		name string
		file Overrides
		cli  Overrides
		want Config
	}{
		{name: "partial file overrides defaults", file: file, want: wantFile},
		{
			name: "CLI overrides file including a value equal to the default",
			file: file,
			cli:  Overrides{Width: new(base.Render.Width), Threads: new(4)},
			want: wantCLIOverFile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolve(tt.file, tt.cli)
			if err != nil {
				t.Fatalf("resolve() error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("resolve() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestResolveCLIRepairsFileListLengthMismatch(t *testing.T) {
	tests := []struct {
		name string
		file Overrides
		cli  Overrides
		want []render.TransformationSpec
	}{
		{
			name: "CLI replaces affine rows and keeps file functions",
			file: Overrides{
				Functions:    []FunctionSpec{{Name: "swirl", Weight: 2}},
				AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}, {1, 0, 1, 0, 1, 0}},
			},
			cli: Overrides{AffineParams: [][]float64{{0.5, 2, 3, 4, 5, 6}}},
			want: []render.TransformationSpec{
				{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 0.5, B: 2, C: 3, D: 4, E: 5, F: 6}},
			},
		},
		{
			name: "CLI replaces functions and keeps file affine rows",
			file: Overrides{
				Functions:    []FunctionSpec{{Name: "swirl", Weight: 2}, {Name: "linear", Weight: 1}},
				AffineParams: [][]float64{{-1, 2, 0, 4, 5, 6}},
			},
			cli: Overrides{Functions: []FunctionSpec{{Name: "sinusoidal", Weight: 0.25}}},
			want: []render.TransformationSpec{
				{Name: "sinusoidal", Weight: 0.25, Affine: flame.Affine{A: -1, B: 2, D: 4, E: 5, F: 6}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := resolve(tt.file, tt.cli)
			if err != nil {
				t.Fatalf("resolve() error: %v", err)
			}

			if got := cfg.Render.Transformations; !slices.Equal(got, tt.want) {
				t.Errorf("transformations = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestResolveRejectsFinalListLengthMismatch(t *testing.T) {
	file := Overrides{
		Functions:    []FunctionSpec{{Name: "linear", Weight: 1}},
		AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}},
	}
	cli := Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}, {Name: "swirl", Weight: 2}}}

	_, err := resolve(file, cli)

	if err == nil || !strings.Contains(err.Error(), "same length") {
		t.Errorf("resolve() error = %v, want a list length error", err)
	}
}

func TestResolveDistinguishesEmptyListsFromAbsentLists(t *testing.T) {
	t.Run("both lists explicitly empty", func(t *testing.T) {
		cfg, err := resolve(Overrides{Functions: []FunctionSpec{}, AffineParams: [][]float64{}}, Overrides{})

		if err != nil || len(cfg.Render.Transformations) != 0 {
			t.Errorf("resolve() = (%+v, %v), want no transformations", cfg.Render.Transformations, err)
		}
	})

	tests := []struct {
		name string
		file Overrides
	}{
		{name: "empty functions only", file: Overrides{Functions: []FunctionSpec{}}},
		{name: "empty affine params only", file: Overrides{AffineParams: [][]float64{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := resolve(tt.file, Overrides{})

			if err == nil || !strings.Contains(err.Error(), "same length") {
				t.Errorf("resolve() error = %v, want a list length error", err)
			}
		})
	}
}

func TestResolveRejectsInvalidFileLayerBeforeCLIReplacement(t *testing.T) {
	tests := []struct {
		name string
		file Overrides
		cli  Overrides
		want string
	}{
		{
			name: "unknown variation",
			file: Overrides{
				Functions:    []FunctionSpec{{Name: "unknown", Weight: 1}},
				AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}},
			},
			cli:  Overrides{Functions: []FunctionSpec{{Name: "linear", Weight: 1}}},
			want: `functions[0]: unknown variation "unknown"`,
		},
		{
			name: "unknown palette",
			file: Overrides{Palette: new("unknown")},
			cli:  Overrides{Palette: new("warm")},
			want: `unknown palette "unknown"`,
		},
		{
			name: "empty palette",
			file: Overrides{Palette: new("")},
			cli:  Overrides{Palette: new("warm")},
			want: `unknown palette ""`,
		},
		{
			name: "unknown preset",
			file: Overrides{Preset: new("unknown")},
			cli:  Overrides{Preset: new("chill")},
			want: `unknown preset "unknown"`,
		},
		{
			name: "empty preset",
			file: Overrides{Preset: new("")},
			cli:  Overrides{Preset: new("chill")},
			want: `unknown preset ""`,
		},
		{
			name: "short affine row",
			file: Overrides{
				Functions:    []FunctionSpec{{Name: "linear", Weight: 1}},
				AffineParams: [][]float64{{1, 0, 0, 0, 1}},
			},
			cli:  Overrides{AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}}},
			want: "affine-params[0]: want 6 coefficients",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := resolve(tt.file, tt.cli)

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("resolve() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestResolveRejectsInvalidCLILayer(t *testing.T) {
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
			_, err := resolve(Overrides{}, tt.cli)

			if err == nil || !strings.Contains(err.Error(), "CLI overrides") || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("resolve() error = %v, want a CLI override error about %s", err, tt.want)
			}
		})
	}
}

func TestResolveDefersWidthValidation(t *testing.T) {
	file := Overrides{Width: new(0)}
	tests := []struct {
		name string
		cli  Overrides
		want int
	}{
		{name: "keeps file zero", want: 0},
		{name: "accepts a positive CLI replacement", cli: Overrides{Width: new(640)}, want: 640},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := resolve(file, tt.cli)
			if err != nil {
				t.Fatalf("resolve() error: %v", err)
			}

			if got := cfg.Render.Width; got != tt.want {
				t.Errorf("width = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestResolveDefersRenderValidation(t *testing.T) {
	cli := Overrides{
		Gamma:        new(math.NaN()),
		Output:       new(""),
		Functions:    []FunctionSpec{{Name: "linear", Weight: 0}},
		AffineParams: [][]float64{{1, 0, 0, 0, 1, math.Inf(1)}},
	}

	cfg, err := resolve(Overrides{}, cli)
	if err != nil {
		t.Fatalf("resolve(): %v", err)
	}

	if !math.IsNaN(cfg.Render.Gamma) || cfg.Output != "" {
		t.Errorf("gamma, output = %g, %q, want NaN, empty", cfg.Render.Gamma, cfg.Output)
	}
	if got := cfg.Render.Transformations; len(got) != 1 || got[0].Weight != 0 || !math.IsInf(got[0].Affine.F, 1) {
		t.Errorf("transformations = %+v, want one with zero weight and +Inf coefficient F", got)
	}
}

func TestResolveOwnsResult(t *testing.T) {
	cli := Overrides{
		Width:        new(640),
		Palette:      new("neon"),
		Functions:    []FunctionSpec{{Name: "swirl", Weight: 2}},
		AffineParams: [][]float64{{1, 0, 1, 0, 1, 0}},
	}
	wantTransformations := []render.TransformationSpec{
		{Name: "swirl", Weight: 2, Affine: flame.Affine{A: 1, C: 1, E: 1}},
	}

	first, err := resolve(Overrides{}, cli)
	if err != nil {
		t.Fatalf("first resolve(): %v", err)
	}
	second, err := resolve(Overrides{}, cli)
	if err != nil {
		t.Fatalf("second resolve(): %v", err)
	}
	if len(first.Render.Palette) == 0 || len(second.Render.Palette) == 0 || len(first.Render.Transformations) == 0 {
		t.Fatal("resolve() omitted the palette or transformations")
	}
	wantColor := second.Render.Palette[0]

	first.Render.Palette[0] = flame.RGB{G: 0.5}
	first.Render.Transformations[0] = render.TransformationSpec{}
	if *cli.Width != 640 || cli.Functions[0].Name != "swirl" || cli.AffineParams[0][2] != 1 {
		t.Errorf("resolve or mutation of the first result changed the input overrides: %+v", cli)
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
