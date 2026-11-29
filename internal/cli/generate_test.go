package cli

import (
	"bytes"
	"errors"
	"flag"
	"moodcover/internal/config"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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
	args := []string{"--width=0", "--iterations=0", "--seed=0", "--gamma=0", "--output=", "--functions=", "--affine-params="}
	want := config.Overrides{
		Width:        new(0),
		Iterations:   new(int64(0)),
		Seed:         new(uint64(0)),
		Gamma:        new(0.0),
		Output:       new(""),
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

func TestParseGenerateRepeatedFlags(t *testing.T) {
	args := []string{
		"--width", "640", "--width=800",
		"--functions=linear:1,swirl:2", "--functions", "sinusoidal:0.5",
		"--affine-params=1,0,0,0,1,0;1,0,1,0,1,0", "--affine-params", "1,0,-1,0,1,0",
	}

	got, err := ParseGenerate(args)
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	o := got.Overrides
	if o.Width == nil || *o.Width != 800 {
		t.Error("want width from the last flag occurrence, 800")
	}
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
		{"fractional integer", []string{"--threads=1.5"}},
		{"negative unsigned integer", []string{"--seed", "-1"}},
		{"integer overflow", []string{"--iterations=9223372036854775808"}},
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
	first, err := ParseGenerate([]string{
		"--config=first.json", "--width=640", "--output=first.png",
		"--functions=linear:1", "--affine-params=1,0,0,0,1,0",
	})
	if err != nil {
		t.Fatalf("first ParseGenerate(): %v", err)
	}

	second, err := ParseGenerate([]string{"--width=800", "--functions=swirl:2", "--affine-params=2,0,0,0,2,0"})
	if err != nil {
		t.Fatalf("second ParseGenerate(): %v", err)
	}

	wantFirst := GenerateArgs{
		ConfigPath: "first.json",
		Overrides: config.Overrides{
			Width:        new(640),
			Output:       new("first.png"),
			Functions:    []config.FunctionSpec{{Name: "linear", Weight: 1}},
			AffineParams: [][]float64{{1, 0, 0, 0, 1, 0}},
		},
	}
	if !reflect.DeepEqual(first, wantFirst) {
		t.Fatalf("first result after second call = %+v, want %+v", first, wantFirst)
	}

	*first.Overrides.Width = 320
	first.Overrides.Functions[0].Name = "horseshoe"
	first.Overrides.AffineParams[0][0] = 3
	first.Overrides.AffineParams[0] = nil

	wantSecond := GenerateArgs{
		Overrides: config.Overrides{
			Width:        new(800),
			Functions:    []config.FunctionSpec{{Name: "swirl", Weight: 2}},
			AffineParams: [][]float64{{2, 0, 0, 0, 2, 0}},
		},
	}
	if !reflect.DeepEqual(second, wantSecond) {
		t.Errorf("second result after mutating the first = %+v, want %+v", second, wantSecond)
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

	names := []string{
		"width", "height", "threads", "symmetry", "iterations", "seed", "buffer-budget",
		"gamma", "viewport", "output", "functions", "affine-params", "config",
	}
	fields := strings.Fields(buf.String())
	for _, name := range names {
		if !slices.Contains(fields, "-"+name) {
			t.Errorf("help is missing flag %q", name)
		}
	}
}

func TestParseGenerateConfigLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cover.json")
	if err := os.WriteFile(path, []byte(`{"width":800,"threads":2,"seed":42}`), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	args, err := ParseGenerate([]string{"--config", path, "--threads", "4", "--seed", "5"})
	if err != nil {
		t.Fatalf("ParseGenerate() error: %v", err)
	}

	cfg, err := config.Load(args.ConfigPath, args.Overrides)
	if err != nil {
		t.Fatalf("config.Load() error: %v", err)
	}

	r := cfg.Render
	if r.Width != 800 || r.Threads != 4 || r.Seed != 5 {
		t.Errorf("width = %d, threads = %d, seed = %d, want 800, 4, 5", r.Width, r.Threads, r.Seed)
	}
}
