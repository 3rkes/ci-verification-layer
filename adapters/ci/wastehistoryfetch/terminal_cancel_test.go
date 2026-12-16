package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	fetch "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type terminalCancelTransport func(*http.Request) (*http.Response, error)

func (f terminalCancelTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type terminalCancelBody struct {
	reader *strings.Reader
	cancel context.CancelFunc
	eof    bool
	closes int
}

func (b *terminalCancelBody) Read(p []byte) (int, error) {
	n, err := b.reader.Read(p)
	if err == io.EOF {
		b.eof = true
	}
	return n, err
}

func (b *terminalCancelBody) Close() error {
	b.closes++
	if b.eof && b.cancel != nil {
		b.cancel()
	}
	return nil
}

func TestTerminalBodyCancellation(t *testing.T) {
	const root = "https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{"GET " + root + "?page=1", "GET " + root + "/17/attempts/1/jobs?page=1"}
	const runs = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":17,"Attempts":1,"Workflow":"check","Created":"2026-01-02T00:00:00Z"}]}`
	const jobs = `{"Repo":"fixture/one","Run":17,"Attempt":1,"Page":1,"Final":true,"Rows":[
 {"ID":"42","Status":"completed","Start":"2026-01-02T00:01:00Z","End":"2026-01-02T00:02:00Z","Runner":"linux"}]}`
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := fetch.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := fetch.Budget{Requests: 5, Pages: 3, Elapsed: time.Minute}
	want := fetch.Observation{
		Repo: "fixture/one", Workflow: "check", Key: fetch.Key{Run: 17, Attempt: 1, Job: 42},
		Job: fetch.Job{ID: "42", Status: "completed", Start: "2026-01-02T00:01:00Z", End: "2026-01-02T00:02:00Z", Runner: "linux"},
	}

	for _, tc := range []struct {
		name     string
		cancel   bool
		complete bool
		reason   string
	}{
		{"cancel_on_close", true, false, "cancelled"},
		{"control", false, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			// No further request can observe cancellation after the only jobs page.
			last := &terminalCancelBody{reader: strings.NewReader(jobs)}
			if tc.cancel {
				last.cancel = cancel
			}
			var trace []string
			transport := terminalCancelTransport(func(r *http.Request) (*http.Response, error) {
				call := r.Method + " " + r.URL.String()
				trace = append(trace, call)
				switch call {
				case wantTrace[0]:
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(runs))}, nil
				case wantTrace[1]:
					return &http.Response{StatusCode: http.StatusOK, Body: last}, nil
				default:
					return nil, fmt.Errorf("unexpected request %s", call)
				}
			})
			got := fetch.ListJobAttempts(ctx, query, transport, true, budget)
			if !slices.Equal(trace, wantTrace) || got.Calls != len(trace) {
				t.Errorf("trace = %q, Calls = %d, want %q and %d", trace, got.Calls, wantTrace, len(wantTrace))
			}
			if !last.eof || last.closes != 1 || (ctx.Err() == context.Canceled) != tc.cancel {
				t.Errorf("terminal EOF = %t, closes = %d, parent error = %v", last.eof, last.closes, ctx.Err())
			}
			if len(got.Records) != 1 || got.Records[0] != want {
				t.Errorf("Records = %+v, want only %+v", got.Records, want)
			}
			if got.Complete != tc.complete || got.Reason != tc.reason {
				t.Errorf("Complete = %t, Reason = %q, want %t, %q", got.Complete, got.Reason, tc.complete, tc.reason)
			}
		})
	}
}
