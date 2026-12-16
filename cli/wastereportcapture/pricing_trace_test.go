package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type pricingTraceReplay struct {
	replay
	runner string
}

func (f *pricingTraceReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := f.replay.RoundTrip(req)
	if err != nil || req.URL.RequestURI() != root+"/1/attempts/2/jobs?page=1" {
		return resp, err
	}
	defer resp.Body.Close()
	var rows []history.Job
	p := page{Rows: &rows}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	if len(rows) != 1 || rows[0].ID != "1" {
		return nil, fmt.Errorf("unexpected retry fixture: %+v", rows)
	}
	rows[0].Runner = f.runner
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp, nil
}

// At f23384b the reader retains Job.Runner, but runCapture omits it when
// constructing execution. All four inputs yield identical JSON. Log that
// comparison so retaining runner evidence later won't break this diagnostic.
func TestCapturePricingTrace(t *testing.T) {
	begin := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: repo, From: begin, To: begin.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 4, Pages: 3, Elapsed: 3 * time.Second}
	key := history.Key{Run: 1, Attempt: 2, Job: 1}
	outputs := make(map[string]bool)
	for _, runner := range []string{"linux", "windows", "macos", "unknown"} {
		t.Run(runner, func(t *testing.T) {
			ctx := context.Background()
			reader := &pricingTraceReplay{runner: runner}
			result := history.ListJobAttempts(ctx, query, reader, true, budget)
			// replay counts only successful GETs to the synthetic host.
			if reader.calls != 4 || result.Calls != 4 {
				t.Fatalf("reader GETs = %d, reported %d", reader.calls, result.Calls)
			}
			var retry history.Observation
			for _, row := range result.Records {
				if row.Key == key {
					if retry.Key == key {
						t.Fatalf("duplicate reader key %+v", key)
					}
					retry = row
				}
			}
			if retry.Key != key || retry.Job.Runner != runner {
				t.Fatalf("want %+v runner %q, got %+v", key, runner, retry)
			}

			command := &pricingTraceReplay{runner: runner}
			var out bytes.Buffer
			if err := runCapture(ctx, &out, command); err != nil {
				t.Fatal(err)
			}
			var got struct {
				capture
				Priced     *int
				ActualBill json.RawMessage
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if command.calls != 4 || got.ReaderCalls != 4 || got.FakeCalls != 4 ||
				got.ObservedSeconds != 63 || got.RetrySeconds != 2 ||
				got.Priced == nil || *got.Priced != 0 || string(got.ActualBill) != "null" {
				t.Fatalf("command GETs = %d, capture = %s", command.calls, &out)
			}
			matches := 0
			for _, e := range got.Executions {
				if e.Key == retry.Key {
					matches++
					if e.Repo != retry.Repo || e.Workflow != retry.Workflow || e.Start != retry.Job.Start || e.Seconds == nil || *e.Seconds != 2 {
						t.Fatalf("reader retry %+v, execution %+v", retry, e)
					}
				}
			}
			if matches != 1 {
				t.Fatalf("found %d executions for %+v", matches, key)
			}
			outputs[out.String()] = true
			t.Logf("reader runner=%q, command retry=%+v", retry.Job.Runner, key)
		})
	}
	t.Logf("distinct command outputs across four runner inputs: %d", len(outputs))
}
