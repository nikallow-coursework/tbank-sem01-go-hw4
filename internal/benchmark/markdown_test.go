package benchmark

import (
	"bytes"
	"errors"
	"moodcover/internal/flame"
	"moodcover/internal/render"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestMarkdownWriter(t *testing.T) {
	sample := func() Report {
		return Report{
			Environment: Environment{OS: "linux", Arch: "amd64", GoVersion: "go1.test", NumCPU: 12, GOMAXPROCS: 6},
			Config: render.Config{
				Width: 40, Height: 24, Threads: 1, Iterations: 5, Seed: 42, Gamma: 2.2000000000000006,
				Symmetry: 3, ViewportHalfExtent: 1.25, BufferBudgetBytes: 12345,
				Transformations: []render.TransformationSpec{
					{Name: "linear", Weight: 1.25, Affine: flame.Affine{A: 1, B: 0.1, C: 0.2, D: 0.3, E: 0.5, F: -0.1234567890123456}},
					{Name: "swirl", Weight: 0.75, Affine: flame.Affine{A: -1, E: 1}},
				},
				Palette: []flame.RGB{{R: 0.1234567890123456, G: 0.25, B: 0.5}, {R: 1, G: 0.5, B: 0.25}},
			},
			Repeats: 2,
			Results: []Result{
				{
					Measurement:   Measurement{Threads: 1, Durations: []time.Duration{1, 3}, PNGPath: "cover [day](1)#?%&|+-1-threads.png"},
					ActiveWorkers: 1, MeanMS: 0.000002, Speedup: 1, Efficiency: 1,
				},
				{
					Measurement:   Measurement{Threads: 8, Durations: []time.Duration{4, 6}, PNGPath: "cover-8-threads.png"},
					ActiveWorkers: 5, MeanMS: 0.000005, Speedup: 0.4, Efficiency: 0.08,
				},
			},
		}
	}
	report := sample()
	var buf bytes.Buffer

	err := (MarkdownWriter{}).Write(&buf, report)
	if err != nil {
		t.Fatalf("MarkdownWriter.Write(): %v", err)
	}

	text := buf.String()
	for _, want := range []string{
		"OS: linux", "Architecture: amd64", "Go version: go1.test", "CPUs: 12", "GOMAXPROCS: 6",
		"Resolution: 40x24", "Iterations: 5", "Seed: 42", "Gamma: 2.2000000000000006",
		"Symmetry: 3", "Viewport half extent: 1.25", "Buffer budget: 12345 bytes", "Repeats: 2",
		"1 workers: 1ns, 3ns", "8 workers: 4ns, 6ns",
		"arithmetic means of full renders without warm-up or file I/O",
		"GC and GOMAXPROCS are unchanged",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("report is missing %q", want)
		}
	}

	wantRows := []string{
		"| Variation | Weight | A | B | C | D | E | F |",
		"| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |",
		"| linear | 1.25 | 1 | 0.1 | 0.2 | 0.3 | 0.5 | -0.1234567890123456 |",
		"| swirl | 0.75 | -1 | 0 | 0 | 0 | 1 | 0 |",
		"| R | G | B |",
		"| ---: | ---: | ---: |",
		"| 0.1234567890123456 | 0.25 | 0.5 |",
		"| 1 | 0.5 | 0.25 |",
		"| Threads | Active | Mean, ms | Speedup | Efficiency | PNG |",
		"| ---: | ---: | ---: | ---: | ---: | --- |",
		"| 1 | 1 | 0.000002 | 1.00 | 100.00% | [PNG](cover%20%5Bday%5D%281%29%23%3F%25%26%7C%2B-1-threads.png) |",
		"| 8 | 5 | 0.000005 | 0.40 | 8.00% | [PNG](cover-8-threads.png) |",
	}
	var rows []string
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, "|") {
			rows = append(rows, line)
		}
	}
	if !slices.Equal(rows, wantRows) {
		t.Errorf("table rows =\n%s\nwant\n%s", strings.Join(rows, "\n"), strings.Join(wantRows, "\n"))
	}

	cause := errors.New("write failed")
	err = (MarkdownWriter{}).Write(failingWriter{err: cause}, report)

	if !errors.Is(err, cause) {
		t.Errorf("Write() = %v, want %v", err, cause)
	}
	if !reflect.DeepEqual(report, sample()) {
		t.Errorf("MarkdownWriter.Write modified the report: %+v", report)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriterFor(t *testing.T) {
	writer, err := WriterFor("results/benchmark.md")

	if _, ok := writer.(MarkdownWriter); err != nil || !ok {
		t.Errorf("WriterFor(.md) = (%T, %v), want MarkdownWriter", writer, err)
	}

	writer, err = WriterFor("results/benchmark.txt")

	if err == nil || writer != nil {
		t.Errorf("WriterFor(.txt) = (%T, %v), want unsupported format error", writer, err)
	}
}
