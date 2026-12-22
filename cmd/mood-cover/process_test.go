package main

import (
	"errors"
	"image"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestBuiltCommand(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "mood-cover.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".") // #nosec G204 -- Builds the local package to a path under t.TempDir.
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build mood-cover: %v\n%s", err, output)
	}

	t.Run("generates PNG", func(t *testing.T) {
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), binary, "--width=40", "--height=24", "--iterations=10000") // #nosec G204 -- Runs the binary built above with test arguments.
		cmd.Dir = dir

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("mood-cover: %v\n%s", err, output)
		}
		img := decodeTestPNG(t, filepath.Join(dir, "result.png"))
		if got, want := img.Bounds().Size(), image.Pt(40, 24); got != want {
			t.Errorf("PNG size = %v, want %v", got, want)
		}
	})

	t.Run("generates batch PNGs", func(t *testing.T) {
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), binary, "batch", "--count=2", "--width=40", "--height=24", "--iterations=10000") // #nosec G204 -- Runs the binary built above with test arguments.
		cmd.Dir = dir

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("mood-cover batch: %v\n%s", err, output)
		}

		want := []string{"cover-5.png", "cover-6.png"}
		if got := batchOutputNames(t, filepath.Join(dir, "results")); !slices.Equal(got, want) {
			t.Errorf("batch outputs = %v, want %v", got, want)
		}
	})

	t.Run("returns syntax exit code", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), binary, "--width=wide") // #nosec G204 -- Runs the binary built above with test arguments.
		cmd.Dir = t.TempDir()

		output, err := cmd.CombinedOutput()

		exitErr, ok := errors.AsType[*exec.ExitError](err)
		if !ok || exitErr.ExitCode() != 2 {
			t.Errorf("mood-cover error = %v, want process exit code 2\n%s", err, output)
		}
	})

	t.Run("returns execution exit code", func(t *testing.T) {
		cmd := exec.CommandContext(t.Context(), binary, "--width=0") // #nosec G204 -- Runs the binary built above with test arguments.
		cmd.Dir = t.TempDir()

		output, err := cmd.CombinedOutput()

		exitErr, ok := errors.AsType[*exec.ExitError](err)
		if !ok || exitErr.ExitCode() != 1 {
			t.Errorf("mood-cover error = %v, want process exit code 1\n%s", err, output)
		}
	})
}
