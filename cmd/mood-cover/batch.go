package main

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"os"
	"path/filepath"
	"strings"
)

func runBatch(args cli.BatchArgs, logger *slog.Logger) error {
	count := args.Count
	if count <= 0 {
		return fmt.Errorf("batch count must be positive, got %d", count)
	}
	if args.OutputDir == "" {
		return errors.New("batch output directory is empty")
	}

	dir := filepath.Clean(args.OutputDir)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("prepare batch output directory %q: %w", dir, err)
	}

	paths := args.ConfigPaths
	if len(paths) == 0 {
		paths = []string{""}
	}

	logger.Info("Batch started", "configurations", len(paths), "images_per_config", count, "output_dir", dir)
	for _, path := range paths {
		source := path
		if source == "" {
			source = "<defaults>"
		}

		cfg, err := config.Load(path, args.Overrides)
		if err != nil {
			return fmt.Errorf("load batch configuration %q: %w", source, err)
		}

		stem := "cover"
		if path != "" {
			base := filepath.Base(path)
			stem = strings.TrimSuffix(base, filepath.Ext(base))
		}

		seed := cfg.Render.Seed
		if uint64(count-1) > math.MaxUint64-seed {
			return fmt.Errorf("seed range overflows uint64 for configuration %q, seed %d, count %d", source, seed, count)
		}

		imageLogger := logger.With("config", source)
		for offset := range count {
			cfg.Render.Seed = seed + uint64(offset)
			filename := fmt.Sprintf("%s-%d.png", stem, cfg.Render.Seed)
			outputPath := filepath.Join(dir, filename)

			if err := renderAndSave(cfg.Render, outputPath, imageLogger); err != nil {
				return fmt.Errorf("generate batch image for configuration %q, seed %d: %w", source, cfg.Render.Seed, err)
			}
		}
	}
	logger.Info("Batch completed")

	return nil
}
