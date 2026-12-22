package cli

import (
	"bytes"
	"moodcover/internal/config"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestParseBatchDefaults(t *testing.T) {
	got, err := ParseBatch(nil)
	if err != nil {
		t.Fatalf("ParseBatch(): %v", err)
	}

	want := BatchArgs{Count: 1, OutputDir: "results"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseBatch() = %+v, want %+v", got, want)
	}
}

func TestParseBatchExplicitFlags(t *testing.T) {
	args := []string{
		"--config", "cover configs/night, blue.json", "--config=day.json",
		"--count=3", "--output-dir", "my covers",
		"--seed=0", "--threads=4", "--width=40", "--palette=neon", "--functions=linear:1",
		"--preset=party",
	}

	got, err := ParseBatch(args)
	if err != nil {
		t.Fatalf("ParseBatch(): %v", err)
	}

	want := BatchArgs{
		ConfigPaths: []string{"cover configs/night, blue.json", "day.json"},
		Count:       3,
		OutputDir:   "my covers",
		Overrides: config.Overrides{
			Width:     new(40),
			Seed:      new(uint64(0)),
			Threads:   new(4),
			Palette:   new("neon"),
			Preset:    new("party"),
			Functions: []config.FunctionSpec{{Name: "linear", Weight: 1}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ParseBatch() = %+v, want %+v", got, want)
	}
}

func TestParseBatchRejectsInvalidSyntax(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"empty config", []string{"--config", ""}},
		{"empty config among repeated paths", []string{"--config=first.json", "--config=", "--config=last.json"}},
		{"threads list", []string{"--threads=1,2"}},
		{"output flag", []string{"--output=image.png"}},
		{"positional argument", []string{"--count=2", "--", "unexpected"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseBatch(tt.args)

			if err == nil {
				t.Errorf("ParseBatch(%q) succeeded, want a syntax error", tt.args)
			}
		})
	}
}

func TestPrintBatchHelp(t *testing.T) {
	var buf bytes.Buffer

	PrintBatchHelp(&buf)

	help := buf.String()
	fields := strings.Fields(help)
	for _, name := range []string{"-config", "-count", "-output-dir", "-threads", "-seed", "-width", "-preset"} {
		if !slices.Contains(fields, name) {
			t.Errorf("batch help is missing %s: %s", name, help)
		}
	}
	if slices.Contains(fields, "-output") {
		t.Errorf("batch help contains unsupported -output: %s", help)
	}

	wantPresets := "(" + strings.Join(config.PresetNames(), ", ") + ")"
	if !strings.Contains(help, wantPresets) {
		t.Errorf("batch help is missing preset names %q", wantPresets)
	}
	wantPalettes := "(" + strings.Join(config.PaletteNames(), ", ") + ")"
	if !strings.Contains(help, wantPalettes) {
		t.Errorf("batch help is missing palette names %q", wantPalettes)
	}
}
