package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

type identity struct {
	Repo    string `json:"repo"`
	Head    string `json:"head_sha"`
	Run     string `json:"run_id"`
	Attempt string `json:"attempt_id"`
}
type event struct {
	identity
	Version    string `json:"version"`
	Runner     string `json:"runner"`
	Test       string `json:"test_id"`
	Occurrence int    `json:"occurrence"`
	Outcome    string `json:"outcome"`
}

// Only buffer one bounded line. Discard oversized output lines whole.
type observer struct {
	identity
	out       io.Writer
	counts    map[string]int
	line      []byte
	oversized bool
	err       error
}

func (o *observer) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 && o.err == nil {
		i := bytes.IndexByte(p, '\n')
		end := i
		if i < 0 {
			end = len(p)
		}
		if len(o.line)+end > 1<<20 {
			o.oversized = true
		}
		if !o.oversized {
			o.line = append(o.line, p[:end]...)
		}
		if i < 0 {
			break
		}
		if !o.oversized {
			o.record()
		}
		o.line = o.line[:0]
		o.oversized = false
		p = p[i+1:]
	}
	return n, nil
}

func (o *observer) record() {
	var row struct{ Action, Package, Test string }
	if json.Unmarshal(o.line, &row) != nil {
		return
	}
	switch row.Action {
	case "pass", "fail", "skip":
	default:
		return
	}
	if row.Package == "" || row.Test == "" {
		return
	}
	// Go import paths cannot contain a colon.
	id := row.Package + ":" + row.Test
	o.counts[id]++
	o.err = json.NewEncoder(o.out).Encode(event{
		identity: o.identity, Version: "test-events.v1", Runner: "go",
		Test: id, Occurrence: o.counts[id], Outcome: row.Action,
	})
}

func run(args []string) int {
	cmd := exec.Command("go", append([]string{"test", "-json"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	path := os.Getenv("GOTEST_EVENTS")
	meta := identity{
		Repo: os.Getenv("GOTEST_REPO"), Head: os.Getenv("GOTEST_HEAD_SHA"),
		Run: os.Getenv("GOTEST_RUN_ID"), Attempt: os.Getenv("GOTEST_ATTEMPT_ID"),
	}
	if path != "" && meta.Repo != "" && meta.Head != "" && meta.Run != "" && meta.Attempt != "" {
		if f, err := os.CreateTemp(filepath.Dir(path), ".gotest-*"); err == nil {
			defer os.Remove(f.Name())
			obs := &observer{identity: meta, out: f, counts: make(map[string]int)}
			cmd.Stdout = io.MultiWriter(os.Stdout, obs)
			defer func() {
				err := f.Close()
				if err == nil && obs.err == nil {
					_ = os.Rename(f.Name(), path)
				}
			}()
		}
	}
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
		return exit.ExitCode()
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}

func main() { os.Exit(run(os.Args[1:])) }
