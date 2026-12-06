package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"moodcover/internal/benchmark"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"moodcover/internal/output"
	"os"
	"path/filepath"
	"strings"
)

func runBenchmark(args cli.BenchmarkArgs, logger *slog.Logger) (err error) {
	reportPath := args.Output
	writer, err := benchmark.WriterFor(reportPath)
	if err != nil {
		return err
	}

	cfg, err := config.Load(args.ConfigPath, config.Overrides{Threads: new(1)})
	if err != nil {
		return err
	}
	environment := benchmark.CurrentEnvironment()

	pngPaths, err := prepareBenchmarkPaths(reportPath, args.Threads)
	if err != nil {
		return err
	}

	created := make([]string, 0, len(pngPaths))
	defer func() {
		if err == nil {
			return
		}

		for _, path := range created {
			if removeErr := os.Remove(path); removeErr != nil {
				err = errors.Join(err, fmt.Errorf("rollback benchmark output %q: %w", path, removeErr))
			}
		}
	}()

	logger.Info("Benchmark started", "modes", len(args.Threads), "repeats", args.Repeats, "output", reportPath)
	mode := cfg.Render
	measurements := make([]benchmark.Measurement, 0, len(args.Threads))
	for i, threads := range args.Threads {
		mode.Threads = threads
		path := pngPaths[i]
		logger.Info("Benchmark mode started", "threads", threads)

		img, durations, measureErr := benchmark.Measure(mode, args.Repeats)
		if measureErr != nil {
			return fmt.Errorf("benchmark with %d workers: %w", threads, measureErr)
		}
		if saveErr := output.SavePNG(path, img); saveErr != nil {
			return fmt.Errorf("benchmark with %d workers: %w", threads, saveErr)
		}

		created = append(created, path)
		measurements = append(measurements, benchmark.Measurement{
			Threads:   threads,
			Durations: durations,
			PNGPath:   filepath.Base(path),
		})
		logger.Info("Benchmark PNG saved", "threads", threads, "output", path)
	}

	report, err := benchmark.Summarize(cfg.Render, environment, args.Repeats, measurements)
	if err != nil {
		return err
	}
	if writeErr := output.WriteNew(reportPath, func(w io.Writer) error {
		return writer.Write(w, report)
	}); writeErr != nil {
		return fmt.Errorf("write benchmark report: %w", writeErr)
	}

	logger.Info("Benchmark completed", "output", reportPath)
	return nil
}

func prepareBenchmarkPaths(reportPath string, threads []int) ([]string, error) {
	prefix, name := filepath.Split(reportPath)
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if stem == "" {
		return nil, fmt.Errorf("benchmark output path %q must have a nonempty report name before .md", reportPath)
	}

	pngPaths := make([]string, len(threads))
	// Preserve the supplied directory prefix for both output types.
	for i, count := range threads {
		pngPaths[i] = fmt.Sprintf("%s%s-%d-threads.png", prefix, stem, count)
	}

	if prefix != "" {
		if err := os.MkdirAll(prefix, 0o750); err != nil {
			return nil, fmt.Errorf("prepare benchmark output directory: %w", err)
		}
	}
	for _, path := range append([]string{reportPath}, pngPaths...) {
		_, err := os.Lstat(path)
		switch {
		case err == nil:
			return nil, fmt.Errorf("benchmark output %q: %w", path, os.ErrExist)
		case !errors.Is(err, os.ErrNotExist):
			return nil, fmt.Errorf("check benchmark output %q: %w", path, err)
		}
	}

	return pngPaths, nil
}
