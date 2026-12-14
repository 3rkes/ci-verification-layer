package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type recordingReader struct{ windows []window }

func (r *recordingReader) Read(_ context.Context, w window) (evidence, error) {
	r.windows = append(r.windows, w)
	return evidence{fullWindow: true}, nil
}
func TestRequest(t *testing.T) {
	r := new(recordingReader)
	var out bytes.Buffer
	if run(context.Background(), r, jsonRenderer{}, &out, io.Discard) != 0 || len(r.windows) != 1 {
		t.Fatal("expected one request")
	}
	w := r.windows[0]
	if w.Start.Format(time.RFC3339) != "2026-11-01T00:00:00Z" || w.End.Sub(w.Start) != 30*24*time.Hour {
		t.Fatal(w)
	}
	if !bytes.Contains(out.Bytes(), []byte(`"status":"unverified","ci_minutes":null`)) {
		t.Fatal(out.String())
	}
}

func TestCommand(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "harness")
	if data, err := exec.Command("go", "build", "-o", exe, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, data)
	}
	for _, tc := range []struct{ fixture, status, minutes string }{
		{"positive", "complete", "42"}, {"zero", "complete", "0"}, {"partial", "unverified", "null"}, {"missing", "unverified", "null"},
	} {
		t.Run(tc.fixture, func(t *testing.T) {
			started := time.Now()
			cmd := exec.Command(exe, tc.fixture)
			var out, diag bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &diag
			if err := cmd.Run(); err != nil || diag.Len() != 0 {
				t.Fatalf("exit %v, stderr %q", err, &diag)
			}
			var got struct {
				Synthetic bool
				Status    string
				Window    window
				Minutes   json.RawMessage `json:"ci_minutes"`
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil || !got.Synthetic || got.Status != tc.status || got.Window != fixedWindow() || string(got.Minutes) != tc.minutes {
				t.Fatalf("stdout %q", &out)
			}
			t.Logf("synthetic elapsed %s", time.Since(started))
		})
	}
	t.Run("invalid", func(t *testing.T) {
		cmd := exec.Command(exe, "untrusted\nargument")
		var diag bytes.Buffer
		cmd.Stderr = &diag
		out, err := cmd.Output()
		if err == nil || cmd.ProcessState.ExitCode() != 2 || len(out) != 0 || diag.String() != "synthetic: invalid fixture\n" {
			t.Fatal("unexpected invalid fixture response")
		}
	})
	t.Run("cancel", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, "wait")
		pipe, err := cmd.StderrPipe()
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		cmd.Stdout = &out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		lines := bufio.NewReader(pipe)
		ready, err := lines.ReadString('\n')
		if err != nil || ready != "synthetic: waiting\n" {
			t.Fatal("reader never became ready")
		}
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			t.Fatal(err)
		}
		rest, err := io.ReadAll(lines)
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil || cmd.ProcessState.ExitCode() != 1 || out.Len() != 0 || string(rest) != "synthetic: canceled\n" {
			t.Fatal(fmt.Sprintf("unexpected cancellation: %v %q %q", err, &out, rest))
		}
	})
}
