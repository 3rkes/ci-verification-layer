package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

const repo = "fixture/one"
const root = "/repos/" + repo + "/actions/runs"
const start = "2026-11-01T00:00:00Z"

type page struct {
	Repo               string
	Run, Attempt, Page int
	Final              bool
	Rows               any
}

type replay struct{ calls, deliveries int }

func job(id, begin, end string) history.Job {
	return history.Job{ID: id, Status: "completed", Start: begin, End: end, Runner: "linux"}
}

func (f *replay) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	if r.Method != "GET" || r.URL.Scheme != "https" || r.URL.Host != "history.invalid" {
		return nil, fmt.Errorf("unexpected synthetic request")
	}
	p := page{Repo: repo, Page: 1, Final: true}
	build := job("1", start, "2026-11-01T00:01:01Z")
	switch r.URL.RequestURI() {
	case root + "?page=1":
		p.Rows = []map[string]any{{"ID": 1, "Attempts": 2, "Workflow": "wf", "Created": "2026-10-20T00:00:00Z"}}
	case root + "/1/attempts/1/jobs?page=1":
		p.Run, p.Attempt, p.Final, p.Rows = 1, 1, false, []history.Job{build}
	case root + "/1/attempts/1/jobs?page=2":
		p.Run, p.Attempt, p.Page, p.Rows = 1, 1, 2, []history.Job{build, job("2", start, ""), job("3", start, "2026-10-31T23:59:59Z")}
	case root + "/1/attempts/2/jobs?page=1":
		p.Run, p.Attempt, p.Rows = 1, 2, []history.Job{job("1", "2026-11-30T23:59:59Z", "2026-12-01T00:00:01Z")}
	default:
		return nil, fmt.Errorf("unknown synthetic page")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	f.calls++
	if rows, ok := p.Rows.([]history.Job); ok {
		f.deliveries += len(rows)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

type execution struct {
	Repo, Workflow string
	history.Key
	Start          string
	Seconds        *float64
	DurationReason history.DurationReason
}
type capture struct {
	Complete                                          bool
	Reason                                            string
	ReaderCalls, FakeCalls, Deliveries, Timed, Priced int
	ObservedSeconds, RetrySeconds                     float64
	FullSeconds, ActualBill                           *float64
	Executions                                        []execution
}

func seconds(row history.Observation) (*float64, error) {
	if row.Job.End == "" {
		return nil, nil
	}
	begin, err := time.Parse(time.RFC3339Nano, row.Job.Start)
	if err != nil {
		return nil, err
	}
	end, err := time.Parse(time.RFC3339Nano, row.Job.End)
	if err != nil {
		return nil, err
	}
	elapsed := end.Sub(begin)
	// Time.Sub saturates when the interval exceeds the duration range.
	if !begin.Add(elapsed).Equal(end) {
		return nil, fmt.Errorf("capture rejected: elapsed duration overflow")
	}
	value := elapsed.Seconds()
	return &value, nil
}

func (f *replay) counts() (int, int) {
	return f.calls, f.deliveries
}

type captureReplay interface {
	http.RoundTripper
	counts() (int, int)
}

func run(out io.Writer) error {
	return runCapture(context.Background(), out, new(replay))
}

func checkTraversal(result history.Result, replayCalls int) error {
	switch {
	case result.Calls != replayCalls:
		return fmt.Errorf("capture rejected: reader and replay call counts disagree")
	case result.Calls != 4:
		return fmt.Errorf("capture rejected: expected four reader calls")
	case result.Complete:
		return fmt.Errorf("capture rejected: expected an incomplete traversal")
	}
	switch result.Reason {
	case string(history.InvalidInterval):
		return nil
	case "limited_or_denied", "budget":
		return fmt.Errorf("capture rejected: unexpected reader reason %s", result.Reason)
	default:
		return fmt.Errorf("capture rejected: unexpected reader reason")
	}
}

func runCapture(ctx context.Context, out io.Writer, f captureReplay) error {
	begin := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	result := history.ListJobAttempts(ctx, history.Query{Repo: repo, From: begin, To: begin.AddDate(0, 0, 30)}, f, true, history.Budget{Requests: 4, Pages: 3, Elapsed: 3 * time.Second})
	if err := ctx.Err(); err != nil {
		return err
	}
	calls, deliveries := f.counts()
	if err := checkTraversal(result, calls); err != nil {
		return err
	}
	c := capture{Complete: result.Complete, Reason: result.Reason, ReaderCalls: result.Calls, FakeCalls: calls, Deliveries: deliveries}
	for _, row := range result.Records {
		s, err := seconds(row)
		if err != nil {
			return err
		}
		c.Executions = append(c.Executions, execution{row.Repo, row.Workflow, row.Key, row.Job.Start, s, row.DurationReason})
		if s != nil {
			c.Timed++
			c.ObservedSeconds += *s
			if row.Key.Attempt > 1 {
				c.RetrySeconds += *s
			}
		}
	}
	return json.NewEncoder(out).Encode(c)
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
