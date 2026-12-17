package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type identity struct {
	Repo    string `json:"repo"`
	Head    string `json:"head_sha"`
	Run     string `json:"run_id"`
	Attempt string `json:"run_attempt_id"`
}
type event struct {
	identity
	Version       string    `json:"version"`
	Runner        string    `json:"runner"`
	Test          string    `json:"test_id"`
	AttemptNumber int       `json:"test_attempt"`
	Result        string    `json:"result"`
	ObservedAt    time.Time `json:"observed_at"`
	Coverage      *[]string `json:"coverage,omitempty"`
	Duration      int64     `json:"duration_ms"`
}

// Bound memory and withhold incomplete artifacts while forwarding all stdout.
type observer struct {
	identity
	out      io.Writer
	ids      map[string]string
	children map[string]bool
	counts   map[string]int
	line     []byte
	err      error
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
			o.err = errors.New("oversized native event")
			return n, nil
		}
		o.line = append(o.line, p[:end]...)
		if i < 0 {
			break
		}
		o.record()
		o.line = o.line[:0]
		p = p[i+1:]
	}
	return n, nil
}

func (o *observer) record() {
	var row struct {
		Action, Package, Test string
		Time                  time.Time
		Elapsed               *float64
	}
	if err := json.Unmarshal(o.line, &row); err != nil {
		o.err = err
		return
	}
	if parent, _, ok := strings.Cut(row.Test, "/"); ok && o.children != nil {
		key := row.Package + ":" + parent
		if o.ids[key] != "" {
			o.children[key] = true
		}
	}
	var result string
	switch row.Action {
	case "pass":
		result = "passed"
	case "fail":
		result = "failed"
	case "skip":
		result = "skipped"
	default:
		return
	}
	if row.Test == "" {
		return
	}
	// Go import paths cannot contain a colon.
	id, approved := o.ids[row.Package+":"+row.Test]
	if !approved {
		return
	}
	if row.Package == "" || row.Time.IsZero() || row.Elapsed == nil || *row.Elapsed < 0 || *row.Elapsed*1000 >= math.MaxInt64 {
		o.err = errors.New("incomplete native event")
		return
	}
	o.counts[id]++
	o.err = json.NewEncoder(o.out).Encode(event{
		identity: o.identity, Version: "test-events.v1", Runner: "go",
		Test: id, AttemptNumber: o.counts[id], Result: result,
		ObservedAt: row.Time.UTC(), Duration: int64(math.Round(*row.Elapsed * 1000)),
	})
}

var headSHA = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

func validID(s string) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= 1024 && strings.TrimSpace(s) != "" && strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) < 0
}

func run(args []string) int {
	cmd := exec.Command("go", append([]string{"test", "-json"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	path := os.Getenv("GOTEST_EVENTS")
	meta := identity{
		Repo: os.Getenv("GOTEST_REPO"), Head: os.Getenv("GOTEST_HEAD_SHA"),
		Run: os.Getenv("GOTEST_RUN_ID"), Attempt: os.Getenv("GOTEST_ATTEMPT_ID"),
	}
	if path != "" && validID(meta.Repo) && headSHA.MatchString(meta.Head) && validID(meta.Run) && validID(meta.Attempt) {
		ids := loadIDs(os.Getenv("CIV_TEST_ID_MAP"), meta)
		if len(ids) > 0 {
			if f, err := os.CreateTemp(filepath.Dir(path), ".gotest-*"); err == nil {
				defer os.Remove(f.Name())
				obs := &observer{identity: meta, ids: ids, out: f, counts: make(map[string]int)}
				if coverageEnabled(args) {
					obs.children = make(map[string]bool)
				}
				cmd.Stdout = io.MultiWriter(os.Stdout, obs)
				defer func() {
					err := f.Close()
					if err == nil && obs.err == nil && len(obs.line) == 0 && len(obs.counts) > 0 && cmd.ProcessState != nil {
						if !enrich(f.Name(), path, obs) {
							_ = os.Rename(f.Name(), path)
						}
					}
				}()
			}
		}
	}
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nativeExitCode(exit)
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}

func main() { os.Exit(run(os.Args[1:])) }
