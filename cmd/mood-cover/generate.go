package main

import (
	"fmt"
	"log/slog"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"moodcover/internal/output"
	"moodcover/internal/render"
	"path/filepath"
)

func runGenerate(args cli.GenerateArgs, logger *slog.Logger) error {
	cfg, err := config.Load(args.ConfigPath, args.Overrides)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	path := filepath.Clean(cfg.Output)
	if filepath.Ext(path) != ".png" {
		return fmt.Errorf("output path %q must have a .png extension", path)
	}

	return renderAndSave(cfg.Render, path, logger)
}

func renderAndSave(cfg render.Config, path string, logger *slog.Logger) error {
	logger.Info("Rendering started",
		"width", cfg.Width,
		"height", cfg.Height,
		"iterations", cfg.Iterations,
		"threads", cfg.Threads,
		"seed", cfg.Seed,
		"symmetry", cfg.Symmetry,
		"output", path,
	)
	img, err := render.Render(cfg)
	if err != nil {
		return fmt.Errorf("render image: %w", err)
	}
	logger.Info("Rendering completed")

	if err := output.SavePNG(path, img); err != nil {
		return fmt.Errorf("save PNG %q: %w", path, err)
	}
	logger.Info("PNG saved", "output", path)

	return nil
}
