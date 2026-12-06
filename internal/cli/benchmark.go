package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// BenchmarkArgs holds the configuration, modes and output path for a benchmark.
type BenchmarkArgs struct {
	ConfigPath string
	Threads    []int
	Repeats    int
	Output     string
}

func newBenchmarkFlagSet(out *BenchmarkArgs) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet("mood-cover benchmark", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	fs.Func("config", "JSON configuration `path` (defaults to built-in settings)", func(path string) error {
		if path == "" {
			return errors.New("configuration path is empty")
		}

		out.ConfigPath = path
		return nil
	})
	threads := fs.String("threads", "1,2,4,8", "Comma-separated worker counts (must include 1)")
	fs.IntVar(&out.Repeats, "repeats", 3, "Number of renderings per worker count")
	out.Output = "benchmark.md"
	fs.Func("output", "Output Markdown `path` (default benchmark.md)", func(path string) error {
		if path == "" {
			return errors.New("output path is empty")
		}

		out.Output = path
		return nil
	})

	return fs, threads
}

// ParseBenchmark parses and validates the benchmark flags.
func ParseBenchmark(args []string) (BenchmarkArgs, error) {
	var out BenchmarkArgs
	fs, threads := newBenchmarkFlagSet(&out)

	if err := parseFlags(fs, args); err != nil {
		return BenchmarkArgs{}, err
	}

	var err error
	out.Threads, err = parseThreads(*threads)
	if err != nil {
		return BenchmarkArgs{}, err
	}
	if out.Repeats <= 0 {
		return BenchmarkArgs{}, fmt.Errorf("repeats must be positive, got %d", out.Repeats)
	}

	return out, nil
}

// PrintBenchmarkHelp writes the benchmark command usage.
func PrintBenchmarkHelp(w io.Writer) {
	fs, _ := newBenchmarkFlagSet(&BenchmarkArgs{})
	fs.SetOutput(w)
	fs.Usage()
}
