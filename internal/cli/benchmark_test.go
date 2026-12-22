package cli

import (
	"bytes"
	"errors"
	"flag"
	"reflect"
	"strings"
	"testing"
)

func TestParseBenchmark(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want BenchmarkArgs
	}{
		{"defaults", nil, BenchmarkArgs{Threads: []int{1, 2, 4, 8}, Repeats: 3, Output: "benchmark.md"}},
		{
			"explicit values",
			[]string{"--config", "my config.json", "--threads= 8 , 1, 2 ", "--repeats=5", "--output=out.md"},
			BenchmarkArgs{ConfigPath: "my config.json", Threads: []int{8, 1, 2}, Repeats: 5, Output: "out.md"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseBenchmark(tt.args)

			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseBenchmark(%q) = (%+v, %v), want (%+v, nil)", tt.args, got, err, tt.want)
			}
		})
	}
}

func TestParseBenchmarkRejectsInvalidArguments(t *testing.T) {
	for _, arg := range []string{
		"--threads=2,4", "--threads=1,2,1", "--threads=1,0", "--threads=1,-2", "--threads=",
		"--threads=1,,2", "--threads=1,two", "--threads=1,9223372036854775808",
		"--repeats=0", "--repeats=-1", "--repeats=many", "--config=", "--output=", "--width=20", "config.json",
	} {
		t.Run(arg, func(t *testing.T) {
			_, err := ParseBenchmark([]string{arg})

			if err == nil {
				t.Errorf("ParseBenchmark(%q) succeeded, want an argument error", arg)
			}
		})
	}
}

func TestBenchmarkHelp(t *testing.T) {
	_, err := ParseBenchmark([]string{"--help"})
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("ParseBenchmark(--help) = %v, want flag.ErrHelp", err)
	}

	var buf bytes.Buffer
	PrintBenchmarkHelp(&buf)

	for _, flagName := range []string{"-config path", "-threads string", "-repeats int", "-output path"} {
		if !strings.Contains(buf.String(), flagName) {
			t.Errorf("benchmark help is missing %q: %s", flagName, buf.String())
		}
	}
}
