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
	batchMode := len(args) > 0 && args[0] == "batch"
	var (
		batch    cli.BatchArgs
		generate cli.GenerateArgs
		err      error
	)
	if batchMode {
		batch, err = cli.ParseBatch(args[1:])
	} else {
		generate, err = cli.ParseGenerate(args)
	}

	if errors.Is(err, flag.ErrHelp) {
		if batchMode {
			cli.PrintBatchHelp(stdout)
		} else {
			_, _ = fmt.Fprintln(stdout, "Generate a fractal flame PNG. All flags are optional.\n"+
				"Command-line flags override JSON settings, which override built-in defaults.\n"+
				"Use mood-cover batch --help for batch image generation.")
			cli.PrintGenerateHelp(stdout)
		}

		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "Error:", err)

		return 2
	}

	logger := slog.New(slog.NewTextHandler(stderr, nil))
	if batchMode {
		err = runBatch(batch, logger)
	} else {
		err = runGenerate(generate, logger)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "Error:", err)

		return 1
	}

	return 0
}
