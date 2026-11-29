package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"moodcover/internal/output"
	"moodcover/internal/render"
	"os"
	"path/filepath"
)

func runGenerate(args cli.GenerateArgs, logger *slog.Logger) error {
	cfg, err := config.Load(args.ConfigPath, args.Overrides)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	if err = checkPNGPath(cfg.Output); err != nil {
		return fmt.Errorf("check output path: %w", err)
	}

	logger.Info("Rendering started",
		"width", cfg.Render.Width,
		"height", cfg.Render.Height,
		"iterations", cfg.Render.Iterations,
		"threads", cfg.Render.Threads,
		"seed", cfg.Render.Seed,
		"symmetry", cfg.Render.Symmetry,
	)
	img, err := render.Render(cfg.Render)
	if err != nil {
		return fmt.Errorf("render image: %w", err)
	}
	logger.Info("Rendering completed")

	logger.Info("Saving PNG", "output", cfg.Output)
	if err := output.SavePNG(cfg.Output, img); err != nil {
		return fmt.Errorf("save PNG %q: %w", cfg.Output, err)
	}
	logger.Info("PNG saved", "output", cfg.Output)

	return nil
}

// checkPNGPath checks the output path without creating the file. SavePNG creates it exclusively.
func checkPNGPath(path string) error {
	if path == "" {
		return errors.New("output path is empty")
	}
	if filepath.Ext(path) != ".png" {
		return fmt.Errorf("output path %q must have a .png extension", path)
	}

	// Keep the original components so Stat resolves symlinks and ".." as SavePNG does.
	parent, _ := filepath.Split(path)
	if parent == "" {
		parent = "."
	}

	info, err := os.Stat(parent)
	if err != nil {
		return fmt.Errorf("stat output parent: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output parent %q is not a directory", parent)
	}

	// Lstat detects dangling links.
	_, err = os.Lstat(path)
	if err == nil {
		return fmt.Errorf("output path %q: %w", path, fs.ErrExist)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("inspect output path: %w", err)
	}

	return nil
}
