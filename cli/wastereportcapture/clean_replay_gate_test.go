package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type cleanGateReplay struct {
	replay
	t        *testing.T
	repair   bool
	requests int
}

func (f *cleanGateReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	const runs = "https://history.invalid/repos/fixture/one/actions/runs"
	want := [...]string{
		runs + "?page=1",
		runs + "/1/attempts/1/jobs?page=1",
		runs + "/1/attempts/1/jobs?page=2",
		runs + "/1/attempts/2/jobs?page=1",
	}
	i := f.requests
	f.requests++
	if i >= len(want) || req.Method != http.MethodGet || req.URL.String() != want[i] {
		f.t.Fatalf("unexpected request %d: %s %s", i+1, req.Method, req.URL)
	}
	resp, err := f.replay.RoundTrip(req)
	if err != nil || resp == nil || resp.StatusCode != http.StatusOK || resp.Body == nil {
		f.t.Fatalf("stock replay failed on request %d: response=%v err=%v", i+1, resp, err)
	}
	if f.repair && i == 2 {
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		reversed := []byte(`"End":"2026-10-31T23:59:59Z"`)
		if err != nil || bytes.Count(body, reversed) != 1 {
			f.t.Fatalf("expected one reversed End on jobs page 2, read error=%v", err)
		}
		fixed := bytes.Replace(body, reversed, []byte(`"End":"2026-11-01T00:00:01Z"`), 1)
		resp.Body = io.NopCloser(bytes.NewReader(fixed))
	}
	return resp, nil
}

func (f *cleanGateReplay) checkCounts() {
	f.t.Helper()
	calls, deliveries := f.counts()
	if f.requests != 4 || calls != f.requests || deliveries != 5 {
		f.t.Fatalf("requests=%d calls=%d deliveries=%d, want 4/4/5", f.requests, calls, deliveries)
	}
}

type cleanGateWriter struct {
	writes int
}

func (w *cleanGateWriter) Write(p []byte) (int, error) {
	w.writes++
	return len(p), nil
}

func TestCleanReplayGate(t *testing.T) {
	ctx := context.Background()
	stock := &cleanGateReplay{t: t}
	var out bytes.Buffer
	if err := runCapture(ctx, &out, stock); err != nil {
		t.Fatal(err)
	}
	stock.checkCounts()
	var doc capture
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("expected one capture document: %v", err)
	}
	if doc.Complete || doc.Reason != "invalid_interval" || doc.ReaderCalls != stock.requests ||
		doc.FakeCalls != stock.requests || doc.Deliveries != 5 {
		t.Fatalf("unexpected stock capture: %+v", doc)
	}

	// Establish the reason independently with the same window and exact request limit.
	probe := &cleanGateReplay{t: t, repair: true}
	begin := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: begin, To: begin.AddDate(0, 0, 30)}
	limit := history.Budget{Requests: 4, Pages: 3, Elapsed: 3 * time.Second}
	got := history.ListJobAttempts(ctx, query, probe, true, limit)
	probe.checkCounts()
	if got.Complete || got.Reason != "budget" || got.Calls != probe.requests || got.Calls != limit.Requests {
		t.Fatalf("expected budget at exact request limit: %+v", got)
	}

	clean := &cleanGateReplay{t: t, repair: true}
	var sink cleanGateWriter
	err := runCapture(ctx, &sink, clean)
	clean.checkCounts()
	if err == nil || sink.writes != 0 {
		t.Fatalf("repaired capture: err=%v writes=%d, want error and zero writes", err, sink.writes)
	}
}
