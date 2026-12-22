package cli

import (
	"flag"
	"fmt"
	"moodcover/internal/config"
	"strings"
)

func registerRenderFlags(fs *flag.FlagSet, out *config.Overrides) config.Overrides {
	values := config.Overrides{
		Width:              fs.Int("width", 0, "Image width in pixels (`int`)"),
		Height:             fs.Int("height", 0, "Image height in pixels (`int`)"),
		Threads:            fs.Int("threads", 0, "Number of rendering workers (`int`)"),
		Symmetry:           fs.Int("symmetry", 0, "Rotational symmetry level (`int`)"),
		Iterations:         fs.Int64("iterations", 0, "Total rendering iterations (`int64`)"),
		Seed:               fs.Uint64("seed", 0, "Random seed (`uint64`)"),
		BufferBudgetBytes:  fs.Uint64("buffer-budget", 0, "Rendering buffer budget in bytes (`uint64`)"),
		Gamma:              fs.Float64("gamma", 0, "Gamma correction (`float64`)"),
		ViewportHalfExtent: fs.Float64("viewport", 0, "Viewport half extent (`float64`)"),
		Preset:             fs.String("preset", "", "Rendering preset `name` ("+strings.Join(config.PresetNames(), ", ")+")"),
		Palette:            fs.String("palette", "", "Color palette `name` ("+strings.Join(config.PaletteNames(), ", ")+")"),
	}

	fs.Func("functions", "Variation names and weights (`name:weight,...`)", func(value string) error {
		functions, err := parseFunctions(value)
		if err != nil {
			return err
		}

		out.Functions = functions
		return nil
	})
	fs.Func("affine-params", "Affine coefficient rows (`a,b,c,d,e,f;...`)", func(value string) error {
		params, err := parseAffineParams(value)
		if err != nil {
			return err
		}

		out.AffineParams = params
		return nil
	})

	return values
}

func applyRenderFlag(name string, values, out *config.Overrides) {
	switch name {
	case "width":
		out.Width = values.Width
	case "height":
		out.Height = values.Height
	case "threads":
		out.Threads = values.Threads
	case "symmetry":
		out.Symmetry = values.Symmetry
	case "iterations":
		out.Iterations = values.Iterations
	case "seed":
		out.Seed = values.Seed
	case "buffer-budget":
		out.BufferBudgetBytes = values.BufferBudgetBytes
	case "gamma":
		out.Gamma = values.Gamma
	case "viewport":
		out.ViewportHalfExtent = values.ViewportHalfExtent
	case "preset":
		out.Preset = values.Preset
	case "palette":
		out.Palette = values.Palette
	}
}

func parseFlags(fs *flag.FlagSet, args []string) error {
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	return nil
}
