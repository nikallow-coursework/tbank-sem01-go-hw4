package main

import (
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBuiltCommand(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "mood-cover.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".") // #nosec G204 -- Builds the local package to a path under t.TempDir.
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build mood-cover: %v\n%s", err, output)
	}

	const outputName = "image.png"
	tests := []struct {
		name     string
		args     []string
		exitCode int
	}{
		{"successful generation", []string{"--width", "40", "--height", "24", "--iterations", "2500", "--seed", "42"}, 0},
		{"CLI error", []string{"--width", "wide"}, 2},
		{"final configuration error", []string{"--width", "0"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			args := append([]string{"--output", outputName}, tt.args...)
			cmd := exec.CommandContext(t.Context(), binary, args...) // #nosec G204 -- Runs the binary built above with arguments defined by the test.
			cmd.Dir = dir

			output, err := cmd.CombinedOutput()

			if got := cmd.ProcessState.ExitCode(); got != tt.exitCode {
				t.Fatalf("mood-cover exit code = %d, want %d (err = %v)\n%s", got, tt.exitCode, err, output)
			}
			if tt.exitCode == 0 {
				img := decodeTestPNG(t, filepath.Join(dir, outputName))
				if got, want := img.Bounds().Size(), image.Pt(40, 24); got != want {
					t.Errorf("PNG size = %v, want %v", got, want)
				}
			}
		})
	}

	t.Run("batch generation", func(t *testing.T) {
		dir := t.TempDir()
		cmd := exec.CommandContext(t.Context(), binary, "batch", // #nosec G204 -- Runs the binary built above with test arguments.
			"--count=2", "--width", "40", "--height", "24")
		cmd.Dir = dir

		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("mood-cover batch: %v\n%s", err, output)
		}
		results := filepath.Join(dir, "results")
		entries, err := os.ReadDir(results)
		if err != nil || len(entries) != 2 || entries[0].Name() != "cover-5.png" || entries[1].Name() != "cover-6.png" {
			t.Fatalf("batch output = %v, err = %v, want cover-5.png and cover-6.png", entries, err)
		}
		img := decodeTestPNG(t, filepath.Join(results, "cover-5.png"))
		if got, want := img.Bounds().Size(), image.Pt(40, 24); got != want {
			t.Errorf("batch PNG size = %v, want %v", got, want)
		}
	})
}
