package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCommand(t *testing.T) {
	name := "wastereport"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	compiler := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		compiler += ".exe"
	}
	build := exec.Command(compiler, "build", "-buildvcs=false", "-o", bin, ".")
	build.Env = append(build.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	full := "synthetic-actions-v1 " + strings.Repeat("C", 30) + "\n"
	for _, tc := range []struct {
		name, arg, input, want string
		code                   int
	}{
		{"help", "--help", "", usage, 0},
		{"option", "PRIVATE", "", usage, 2},
		{"complete", "--fixture", full, "synthetic evidence: complete\n", 0},
		{"partial", "--fixture", strings.Replace(full, "C", "P", 1), "synthetic evidence: partial\n", 1},
		{"missing-day", "--fixture", strings.Replace(full, "C", "?", 1), "synthetic evidence: partial\n", 1},
		{"unknown", "--fixture", strings.ReplaceAll(full, "C", "?"), "synthetic evidence: unavailable\n", 1},
		{"empty", "--fixture", "", "synthetic evidence: unavailable\n", 1},
		{"trailing", "--fixture", full + "PRIVATE", "synthetic evidence: unavailable\n", 1},
		{"invalid-day", "--fixture", strings.Replace(full, "C", "!", 1), "synthetic evidence: unavailable\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, tc.arg)
			cmd.Stdin = strings.NewReader(tc.input)
			out, err := cmd.CombinedOutput()
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != tc.code || string(out) != tc.want {
				t.Fatalf("unexpected exit or output: %v %q", err, out)
			}
		})
	}
	t.Run("stalled-input", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, bin, "--fixture")
		input, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		defer input.Close()
		out, err := cmd.CombinedOutput()
		if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 124 || len(out) != 0 {
			t.Fatalf("unexpected timeout result: %v %q", err, out)
		}
	})
}
