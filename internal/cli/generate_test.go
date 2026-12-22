package cli

import (
	"bytes"
	"errors"
	"flag"
	"math"
	"moodcover/internal/config"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParseGenerateWithoutOverrides(t *testing.T) {
	tests := []struct {
		name string
		args []string
		path string
	}{
		{name: "no arguments"},
		{name: "config path with spaces", args: []string{"--config", "cover configs/night.json"}, path: "cover configs/night.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseGenerate(tt.args)
			if err != nil {
				t.Fatalf("ParseGenerate() error: %v", err)
			}

			if got.ConfigPath != tt.path {
				t.Errorf("ConfigPath = %q, want %q", got.ConfigPath, tt.path)
			}
			if !reflect.DeepEqual(got.Overrides, config.Overrides{}) {
				t.Errorf("Overrides = %+v, want all fields nil", got.Overrides)
			}
		})
	}
}

func TestParseGenerateSupportedFlags(t *testing.T) {
	args := []string{
		"--config=cover.json", "--width", "800", "--height=600", "--threads", "4", "--symmetry=3",
		"--iterations", "5000000000", "--seed=9223372036854775808", "--buffer-budget", "6442450944",
		"--gamma=2.5", "--viewport", "1.75", "--output", "my covers/night.png",
		"--palette", "cold", "--preset", "focus",
		"--functions=swirl:0.5", "--affine-params", "1,0,-0.5,0,1,0",
	}
	want := GenerateArgs{
		ConfigPath: "cover.json",
		Overrides: config.Overrides{
			Width:              new(800),
			Height:             new(600),
			Threads:            new(4),
			Symmetry:           new(3),
			Iterations:         new(int64(5_000_000_000)),
			Seed:               new(uint64(1 << 63)),
			BufferBudgetBytes:  new(uint64(6 << 30)),
			Gamma:              new(2.5),
			ViewportHalfExtent: new(1.75),
			Output:             new("my covers/night.png"),
			Palette:            new("cold"),
			Preset:             new("focus"),
			Functions:          []config.FunctionSpec{{Name: "swirl", Weight: 0.5}},
			AffineParams:       [][]float64{{1, 0, -0.5, 0, 1, 0}},
		},
	}

	got, err := ParseGenerate(args)
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseGenerate() = %+v, want %+v", got, want)
	}
}

func TestParseGeneratePreservesExplicitZeroValues(t *testing.T) {
	args := []string{
		"--width=0", "--iterations=0", "--seed=0", "--gamma=0", "--output=", "--palette=", "--preset=",
		"--functions=", "--affine-params=",
	}
	want := config.Overrides{
		Width:        new(0),
		Iterations:   new(int64(0)),
		Seed:         new(uint64(0)),
		Gamma:        new(0.0),
		Output:       new(""),
		Palette:      new(""),
		Preset:       new(""),
		Functions:    []config.FunctionSpec{},
		AffineParams: [][]float64{},
	}

	got, err := ParseGenerate(args)
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	if !reflect.DeepEqual(got.Overrides, want) {
		t.Errorf("Overrides = %#v, want %#v", got.Overrides, want)
	}
}

func TestParseGenerateReplacesRepeatedLists(t *testing.T) {
	args := []string{
		"--functions=linear:1,swirl:2", "--functions", "sinusoidal:0.5",
		"--affine-params=1,0,0,0,1,0;1,0,1,0,1,0", "--affine-params", "1,0,-1,0,1,0",
	}

	got, err := ParseGenerate(args)
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	o := got.Overrides
	if want := []config.FunctionSpec{{Name: "sinusoidal", Weight: 0.5}}; !slices.Equal(o.Functions, want) {
		t.Errorf("Functions = %v, want %v", o.Functions, want)
	}
	if want := [][]float64{{1, 0, -1, 0, 1, 0}}; !slices.EqualFunc(o.AffineParams, want, slices.Equal) {
		t.Errorf("AffineParams = %v, want %v", o.AffineParams, want)
	}
}

func TestParseGenerateRejectsInvalidSyntax(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"unknown flag", []string{"--unknown"}},
		{"missing value", []string{"--output"}},
		{"empty config", []string{"--config", ""}},
		{"empty final config", []string{"--config=valid.json", "--config="}},
		{"fractional integer", []string{"--threads=1.5"}},
		{"negative unsigned integer", []string{"--seed", "-1"}},
		{"int overflow", []string{"--width=" + strconv.FormatUint(uint64(math.MaxInt)+1, 10)}},
		{"int64 overflow", []string{"--iterations=9223372036854775808"}},
		{"uint64 overflow", []string{"--seed=18446744073709551616"}},
		{"float64 overflow", []string{"--gamma=1e309"}},
		{"invalid first scalar", []string{"--width=wide", "--width=80"}},
		{"positional argument", []string{"cover.json"}},
		{"positional argument after terminator", []string{"--width=800", "--", "cover.json"}},
		{"invalid first functions list", []string{"--functions=linear", "--functions=linear:1"}},
		{"invalid first affine list", []string{"--affine-params=1,oops,0,0,1,0", "--affine-params=1,0,0,0,1,0"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseGenerate(tt.args)

			if err == nil {
				t.Errorf("ParseGenerate(%q) succeeded, want an error", tt.args)
			}
		})
	}
}

func TestParseGenerateDefersSemanticValidation(t *testing.T) {
	args := []string{"--threads=-2", "--functions=unknown:-0.5", "--affine-params=1,0,0,0,1"}

	got, err := ParseGenerate(args)
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	o := got.Overrides
	if o.Threads == nil || *o.Threads != -2 {
		t.Error("want threads = -2 for later validation")
	}
	if want := []config.FunctionSpec{{Name: "unknown", Weight: -0.5}}; !slices.Equal(o.Functions, want) {
		t.Errorf("Functions = %v, want %v", o.Functions, want)
	}
	if want := [][]float64{{1, 0, 0, 0, 1}}; !slices.EqualFunc(o.AffineParams, want, slices.Equal) {
		t.Errorf("AffineParams = %v, want %v", o.AffineParams, want)
	}
}

func TestParseGenerateKeepsCallsIndependent(t *testing.T) {
	flags := []string{"--config=cover.json", "--width=640", "--functions=linear:1", "--affine-params=1,0,0,0,1,0"}
	want := GenerateArgs{
		ConfigPath: "cover.json",
		Overrides: config.Overrides{
			Width:        new(640),
			Functions:    []config.FunctionSpec{{Name: "linear", Weight: 1}},
			AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}},
		},
	}

	first, err := ParseGenerate(flags)
	if err != nil {
		t.Fatalf("first ParseGenerate(): %v", err)
	}

	second, err := ParseGenerate(flags)
	if err != nil {
		t.Fatalf("second ParseGenerate(): %v", err)
	}

	if !reflect.DeepEqual(first, want) {
		t.Fatalf("first parse = %+v, want %+v", first, want)
	}

	*first.Overrides.Width = 320
	first.Overrides.Functions[0].Name = "horseshoe"
	first.Overrides.AffineParams[0][0] = 3

	if !reflect.DeepEqual(second, want) {
		t.Errorf("second parse after mutating the first = %+v, want %+v", second, want)
	}

	wantThird := GenerateArgs{Overrides: config.Overrides{Height: new(480)}}

	third, err := ParseGenerate([]string{"--height=480"})
	if err != nil {
		t.Fatalf("third ParseGenerate(): %v", err)
	}

	if !reflect.DeepEqual(third, wantThird) {
		t.Errorf("third parse = %+v, want only height", third)
	}
}

func TestParseGenerateHelp(t *testing.T) {
	for _, arg := range []string{"-h", "--help"} {
		t.Run(arg, func(t *testing.T) {
			_, err := ParseGenerate([]string{arg})

			if !errors.Is(err, flag.ErrHelp) {
				t.Errorf("ParseGenerate(%q) error = %v, want flag.ErrHelp", arg, err)
			}
		})
	}
}

func TestPrintGenerateHelp(t *testing.T) {
	var buf bytes.Buffer

	PrintGenerateHelp(&buf)

	help := buf.String()
	for _, want := range []string{
		"-width int", "-iterations int64", "-seed uint64", "-buffer-budget uint64",
		"-gamma float64", "-viewport float64", "-output path", "-palette name", "-preset name",
		"-functions name:weight,...", "-affine-params a,b,c,d,e,f;...",
	} {
		if !strings.Contains(help, want+"\n") {
			t.Errorf("help is missing %q", want)
		}
	}

	wantPresets := "(" + strings.Join(config.PresetNames(), ", ") + ")"
	if !strings.Contains(help, wantPresets) {
		t.Errorf("help is missing preset names %q", wantPresets)
	}
	wantPalettes := "(" + strings.Join(config.PaletteNames(), ", ") + ")"
	if !strings.Contains(help, wantPalettes) {
		t.Errorf("help is missing palette names %q", wantPalettes)
	}
}

func TestParseGenerateConfigLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cover.json")
	if err := os.WriteFile(path, []byte(`{"width":800,"threads":2,"seed":42}`), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	args, err := ParseGenerate([]string{"--config", path, "--threads", "4"})
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	cfg, err := config.Load(args.ConfigPath, args.Overrides)
	if err != nil {
		t.Fatalf("config.Load() error: %v", err)
	}

	r := cfg.Render
	if r.Width != 800 || r.Threads != 4 || r.Seed != 42 {
		t.Errorf("width = %d, threads = %d, seed = %d, want 800, 4, 42", r.Width, r.Threads, r.Seed)
	}
}
