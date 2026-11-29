package cli

import (
	"errors"
	"flag"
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

func newBatchFlagSet(out *BatchArgs) (*flag.FlagSet, config.Overrides) {
	fs := flag.NewFlagSet("mood-cover batch", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	values := registerRenderFlags(fs, &out.Overrides)
	fs.Func("config", "JSON configuration `path` (repeatable)", func(path string) error {
		if path == "" {
			return errors.New("configuration path is empty")
		}

		out.ConfigPaths = append(out.ConfigPaths, path)
		return nil
	})
	fs.IntVar(&out.Count, "count", 1, "Number of images per configuration")
	fs.StringVar(&out.OutputDir, "output-dir", "results", "Output directory for generated PNGs")

	return fs, values
}

// ParseBatch parses arguments for batch image generation.
func ParseBatch(args []string) (BatchArgs, error) {
	var out BatchArgs
	fs, values := newBatchFlagSet(&out)

	if err := parseFlags(fs, args); err != nil {
		return BatchArgs{}, err
	}

	fs.Visit(func(f *flag.Flag) {
		applyRenderFlag(f.Name, &values, &out.Overrides)
	})

	return out, nil
}

// PrintBatchHelp writes the batch command usage.
func PrintBatchHelp(w io.Writer) {
	fs, _ := newBatchFlagSet(&BatchArgs{})
	fs.SetOutput(w)
	fs.Usage()
}
