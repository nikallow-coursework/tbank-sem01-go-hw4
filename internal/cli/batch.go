package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"moodcover/internal/config"
)

// BatchArgs holds the arguments for generating a sequence of images per configuration.
type BatchArgs struct {
	ConfigPaths []string
	Overrides   config.Overrides
	Count       int
	OutputDir   string
}

type batchFlags struct {
	common      renderFlags
	configPaths []string
	threads     int
	count       int
	outputDir   string
}

func newBatchFlagSet() (*flag.FlagSet, *batchFlags) {
	fs := flag.NewFlagSet("mood-cover batch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	f := new(batchFlags)
	f.common.register(fs)

	fs.Func("config", "Path to a JSON configuration (repeatable)", func(path string) error {
		if path == "" {
			return errors.New("configuration path is empty")
		}

		f.configPaths = append(f.configPaths, path)
		return nil
	})
	fs.IntVar(&f.threads, "threads", 0, "Number of rendering workers")
	fs.IntVar(&f.count, "count", 1, "Number of images per configuration")
	fs.StringVar(&f.outputDir, "output-dir", "results", "Output directory for generated PNGs")

	return fs, f
}

// ParseBatch parses arguments for batch image generation.
func ParseBatch(args []string) (BatchArgs, error) {
	fs, f := newBatchFlagSet()

	if err := fs.Parse(args); err != nil {
		return BatchArgs{}, err
	}
	if fs.NArg() != 0 {
		return BatchArgs{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	var overrides config.Overrides
	fs.Visit(func(flag *flag.Flag) {
		if flag.Name == "threads" {
			overrides.Threads = &f.threads
		} else {
			f.common.applyOverride(&overrides, flag.Name)
		}
	})

	return BatchArgs{
		ConfigPaths: f.configPaths,
		Overrides:   overrides,
		Count:       f.count,
		OutputDir:   f.outputDir,
	}, nil
}

// PrintBatchHelp writes the batch command usage.
func PrintBatchHelp(w io.Writer) {
	fs, _ := newBatchFlagSet()
	fs.SetOutput(w)
	fs.Usage()
}
