// Command mood-cover generates fractal flame PNG images.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"moodcover/internal/cli"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	var parseErr error
	var printHelp func(io.Writer)

	var command string
	if len(args) > 0 {
		command = args[0]
	}

	switch command {
	case "batch":
		batch, err := cli.ParseBatch(args[1:])
		if err == nil {
			return reportError(stderr, runBatch(batch, logger), 1)
		}
		parseErr, printHelp = err, cli.PrintBatchHelp
	case "benchmark":
		benchmark, err := cli.ParseBenchmark(args[1:])
		if err == nil {
			return reportError(stderr, runBenchmark(benchmark, logger), 1)
		}
		parseErr, printHelp = err, cli.PrintBenchmarkHelp
	default:
		generate, err := cli.ParseGenerate(args)
		if err == nil {
			return reportError(stderr, runGenerate(generate, logger), 1)
		}
		parseErr, printHelp = err, cli.PrintGenerateHelp
	}

	if errors.Is(parseErr, flag.ErrHelp) {
		printHelp(stdout)
		return 0
	}

	return reportError(stderr, parseErr, 2)
}

func reportError(stderr io.Writer, err error, code int) int {
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "Error:", err)
		return code
	}

	return 0
}
