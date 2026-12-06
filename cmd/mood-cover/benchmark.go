package main

import (
	"fmt"
	"io"
	"log/slog"
	"moodcover/internal/benchmark"
	"moodcover/internal/cli"
	"moodcover/internal/config"
	"moodcover/internal/output"
	"path/filepath"
	"strings"
)

func runBenchmark(args cli.BenchmarkArgs, logger *slog.Logger) error {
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

	prefix, name := filepath.Split(reportPath)
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if stem == "" {
		return fmt.Errorf("benchmark output path %q must have a nonempty report name before .md", reportPath)
	}

	logger.Info("Benchmark started", "modes", len(args.Threads), "repeats", args.Repeats, "output", reportPath)
	mode := cfg.Render
	measurements := make([]benchmark.Measurement, 0, len(args.Threads))
	for _, threads := range args.Threads {
		mode.Threads = threads
		path := fmt.Sprintf("%s%s-%d-threads.png", prefix, stem, threads)
		logger.Info("Benchmark mode started", "threads", threads)

		img, durations, measureErr := benchmark.Measure(mode, args.Repeats)
		if measureErr != nil {
			return fmt.Errorf("benchmark with %d workers: %w", threads, measureErr)
		}
		if saveErr := output.SavePNG(path, img); saveErr != nil {
			return fmt.Errorf("benchmark with %d workers: %w", threads, saveErr)
		}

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
	if writeErr := output.WriteFile(reportPath, func(w io.Writer) error {
		return writer.Write(w, report)
	}); writeErr != nil {
		return fmt.Errorf("write benchmark report: %w", writeErr)
	}

	logger.Info("Benchmark completed", "output", reportPath)
	return nil
}
