package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Timestamp the complete line independently of the race runtime's exit delay.
// exec.Wait joins the stdout copier before the test inspects these fields.
type decisionOutput struct {
	buf bytes.Buffer
	at  time.Time
}

func (o *decisionOutput) Write(p []byte) (int, error) {
	if bytes.Contains(p, []byte("\n")) {
		o.at = time.Now()
	}
	return o.buf.Write(p)
}

func TestProcessDecisionDeadline(t *testing.T) {
	const (
		path     = "src/widget.py\x00"
		response = `{"tests":["a"],"confidence":1,"full_suite":false,"skip_reasons":{"middle":"unchanged"}}`
		narrow   = `{"full_suite":false,"tests":["a"],"skip_reasons":{"middle":"unchanged"}}` + "\n"
		full     = `{"full_suite":true}` + "\n"
		budget   = 3 * time.Second
		slack    = 750 * time.Millisecond
	)
	for _, tc := range []struct {
		name, input   string
		hold, delayed bool
		requests      int32
		want          string
	}{
		{name: "empty pipe", hold: true, want: full},
		{name: "path without EOF", input: path, hold: true, want: full},
		{name: "late EOF", input: path, delayed: true, requests: 1, want: full},
		{name: "prompt", input: path, requests: 1, want: narrow},
		{name: "malformed", input: "truncated", want: full},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			canceled := make(chan time.Time, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				io.Copy(io.Discard, r.Body)
				if tc.delayed {
					// A fresh HTTP budget would accept this valid response at ~4.4s.
					select {
					case <-r.Context().Done():
						canceled <- time.Now()
						return
					case <-time.After(2200 * time.Millisecond):
					}
				}
				io.WriteString(w, response)
			}))
			defer server.Close()

			watchdog, cancel := context.WithTimeout(context.Background(), 9*time.Second)
			defer cancel()
			cmd := exec.CommandContext(watchdog, os.Args[0], "-api", server.URL, "-repo", "org/repo",
				"-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40),
				"-runner", "pytest", "-min-confidence", "0.9")
			cmd.Env = append(os.Environ(), "CI_SELECT_TEST_CHILD=1")
			var out decisionOutput
			var stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &stderr
			in, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			defer in.Close()
			start := time.Now()
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			if tc.input != "" {
				if _, err := io.WriteString(in, tc.input); err != nil {
					t.Error(err)
				}
			}
			if tc.delayed {
				time.Sleep(2200 * time.Millisecond)
			}
			if !tc.hold {
				if err := in.Close(); err != nil {
					t.Error(err)
				}
			}
			if err := cmd.Wait(); err != nil {
				t.Fatalf("child failed: %v, stderr %q", err, stderr.String())
			}
			elapsed := time.Since(start)
			server.Close()
			if tc.delayed {
				select {
				case at := <-canceled:
					if delay := at.Sub(start); delay > budget+slack {
						t.Fatalf("request canceled late at %v", delay)
					}
				default:
					t.Fatal("server did not observe in-flight cancellation")
				}
			}
			if out.buf.String() != tc.want || stderr.Len() != 0 || calls.Load() != tc.requests {
				t.Fatalf("stdout %q, stderr %q, requests %d", out.buf.String(), stderr.String(), calls.Load())
			}
			min, max := time.Duration(0), 2*time.Second
			if tc.hold || tc.delayed {
				min, max = budget-100*time.Millisecond, budget+slack
			}
			if line := out.at.Sub(start); line < min || line > max || elapsed > max+1500*time.Millisecond {
				t.Fatalf("line at %v (want %v to %v), exit at %v", line, min, max, elapsed)
			}
		})
	}
}

// Model a deadline that has passed while the timer callback is still pending.
// Err and Done remain those of the underlying live context.
type pendingDeadline struct {
	context.Context
	at time.Time
}

func (c pendingDeadline) Deadline() (time.Time, bool) { return c.at, true }

func TestLateEOFDoesNotDispatch(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	args := []string{"-api", server.URL, "-repo", "org/repo",
		"-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40),
		"-runner", "pytest", "-min-confidence", "0.9"}
	// Wait for the worker itself so choose cannot hide a late dispatch.
	// Release EOF only after both the path read and the deadline.
	ctx := pendingDeadline{context.Background(), time.Now().Add(50 * time.Millisecond)}
	reader, writer := io.Pipe()
	defer reader.Close()
	defer writer.Close()
	done := make(chan decision, 1)
	go func() {
		defer reader.Close()
		done <- chooseWithContext(ctx, args, reader)
	}()
	if _, err := io.WriteString(writer, "src/widget.py\x00"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Until(ctx.at))
	writer.Close()
	select {
	case got := <-done:
		if !got.Full || calls.Load() != 0 {
			t.Fatalf("decision %+v, requests %d", got, calls.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not finish after EOF")
	}
}
