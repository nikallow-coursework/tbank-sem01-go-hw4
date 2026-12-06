// Package cli parses command-line arguments for mood-cover.
package cli

import (
	"errors"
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

func newGenerateFlagSet(out *GenerateArgs) (*flag.FlagSet, config.Overrides) {
	fs := flag.NewFlagSet("mood-cover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	values := registerRenderFlags(fs, &out.Overrides)
	fs.StringVar(&out.ConfigPath, "config", "", "JSON configuration `path`")
	values.Output = fs.String("output", "", "Output PNG `path`")

	return fs, values
}

// ParseGenerate parses arguments for a single image generation.
func ParseGenerate(args []string) (GenerateArgs, error) {
	var out GenerateArgs
	fs, values := newGenerateFlagSet(&out)

	if err := parseFlags(fs, args); err != nil {
		return GenerateArgs{}, err
	}

	var configSet bool
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "config":
			configSet = true
		case "output":
			out.Overrides.Output = values.Output
		default:
			applyRenderFlag(f.Name, &values, &out.Overrides)
		}
	})

	if configSet && out.ConfigPath == "" {
		return GenerateArgs{}, errors.New("configuration path is empty")
	}

	return out, nil
}

// PrintGenerateHelp writes the generation command usage.
func PrintGenerateHelp(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Generate a fractal flame PNG. All flags are optional.\n"+
		"Command-line flags override JSON settings, which override built-in defaults.\n"+
		"Use mood-cover batch --help for batch image generation.\n"+
		"Use mood-cover benchmark --help for rendering benchmarks.")

	fs, _ := newGenerateFlagSet(&GenerateArgs{})
	fs.SetOutput(w)
	fs.Usage()
}
