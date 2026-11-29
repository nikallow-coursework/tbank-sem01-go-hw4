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
	generate, err := cli.ParseGenerate(args)
	if errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprintln(stdout, "Generate a fractal flame PNG. All flags are optional.\n"+
			"Command-line flags override JSON settings, which override built-in defaults.")
		cli.PrintGenerateHelp(stdout)

		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "Error:", err)

		return 2
	}

	logger := slog.New(slog.NewTextHandler(stderr, nil))
	if err := runGenerate(generate, logger); err != nil {
		_, _ = fmt.Fprintln(stderr, "Error:", err)

		return 1
	}

	return 0
}
