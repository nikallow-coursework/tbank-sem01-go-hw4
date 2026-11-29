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
		"--seed=0", "--threads=2", "--threads=4", "--width=40", "--functions=linear:1",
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
		want string
	}{
		{"empty config", []string{"--config=valid.json", "--config="}, "configuration path is empty"},
		{"threads list", []string{"--threads=1,2"}, "invalid value"},
		{"output flag", []string{"--output=image.png"}, "flag provided but not defined"},
		{"positional argument", []string{"--count=2", "--", "unexpected"}, "unexpected argument"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseBatch(tt.args)

			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("ParseBatch(%q) error = %v, want %q", tt.args, err, tt.want)
			}
		})
	}
}

func TestPrintBatchHelp(t *testing.T) {
	var buf bytes.Buffer

	PrintBatchHelp(&buf)

	fields := strings.Fields(buf.String())
	for _, name := range []string{"-config", "-count", "-output-dir", "-threads", "-seed", "-width"} {
		if !slices.Contains(fields, name) {
			t.Errorf("batch help is missing %s: %s", name, buf.String())
		}
	}
	if slices.Contains(fields, "-output") {
		t.Errorf("batch help contains unsupported -output: %s", buf.String())
	}
}
