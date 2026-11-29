// Package cli parses command-line arguments for mood-cover.
package cli

import (
	"flag"
	"fmt"
	"io"
	"moodcover/internal/config"
)

// GenerateArgs holds the explicitly supplied generation arguments.
type GenerateArgs struct {
	ConfigPath string
	Overrides  config.Overrides
}

type generateFlags struct {
	common     renderFlags
	configPath string
	output     string
	threads    int
}

func newGenerateFlagSet() (*flag.FlagSet, *generateFlags) {
	fs := flag.NewFlagSet("mood-cover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	f := new(generateFlags)
	f.common.register(fs)

	fs.StringVar(&f.configPath, "config", "", "Path to a JSON configuration")
	fs.StringVar(&f.output, "output", "", "Output PNG path")
	fs.IntVar(&f.threads, "threads", 0, "Number of rendering workers")

	return fs, f
}

// ParseGenerate parses arguments for a single image generation.
func ParseGenerate(args []string) (GenerateArgs, error) {
	fs, f := newGenerateFlagSet()

	if err := fs.Parse(args); err != nil {
		return GenerateArgs{}, err
	}
	if fs.NArg() != 0 {
		return GenerateArgs{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	var overrides config.Overrides

	fs.Visit(func(flag *flag.Flag) {
		switch flag.Name {
		case "config":
			// The configuration path is not a rendering override.
		case "output":
			overrides.Output = &f.output
		case "threads":
			overrides.Threads = &f.threads
		default:
			f.common.applyOverride(&overrides, flag.Name)
		}
	})

	return GenerateArgs{
		ConfigPath: f.configPath,
		Overrides:  overrides,
	}, nil
}

// PrintGenerateHelp writes the generation command usage.
func PrintGenerateHelp(w io.Writer) {
	fs, _ := newGenerateFlagSet()
	fs.SetOutput(w)
	fs.Usage()
}
