package cli

import (
	"flag"
	"moodcover/internal/config"
)

type renderFlags struct {
	width, height, symmetry int
	iterations              int64
	seed, bufferBudget      uint64
	gamma, viewport         float64

	functions    []config.FunctionSpec
	affineParams [][]float64
}

func (f *renderFlags) register(fs *flag.FlagSet) {
	fs.IntVar(&f.width, "width", 0, "Image width")
	fs.IntVar(&f.height, "height", 0, "Image height")
	fs.IntVar(&f.symmetry, "symmetry", 0, "Rotational symmetry level")
	fs.Int64Var(&f.iterations, "iterations", 0, "Total rendering iterations")
	fs.Uint64Var(&f.seed, "seed", 0, "Random seed")
	fs.Uint64Var(&f.bufferBudget, "buffer-budget", 0, "Rendering buffer budget in bytes")
	fs.Float64Var(&f.gamma, "gamma", 0, "Gamma correction")
	fs.Float64Var(&f.viewport, "viewport", 0, "Viewport half extent")

	fs.Func("functions", "Variation names and weights (name:weight,...)", func(value string) error {
		functions, err := parseFunctions(value)
		if err != nil {
			return err
		}

		f.functions = functions
		return nil
	})

	fs.Func("affine-params", "Affine coefficient rows (a,b,c,d,e,f;...)", func(value string) error {
		params, err := parseAffineParams(value)
		if err != nil {
			return err
		}

		f.affineParams = params
		return nil
	})
}

func (f *renderFlags) applyOverride(out *config.Overrides, name string) {
	switch name {
	case "width":
		out.Width = &f.width
	case "height":
		out.Height = &f.height
	case "symmetry":
		out.Symmetry = &f.symmetry
	case "iterations":
		out.Iterations = &f.iterations
	case "seed":
		out.Seed = &f.seed
	case "buffer-budget":
		out.BufferBudgetBytes = &f.bufferBudget
	case "gamma":
		out.Gamma = &f.gamma
	case "viewport":
		out.ViewportHalfExtent = &f.viewport
	case "functions":
		out.Functions = f.functions
	case "affine-params":
		out.AffineParams = f.affineParams
	}
}
