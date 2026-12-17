package wastehistoryfetch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const repo = "fixture/one"
const root = "/repos/" + repo + "/actions/runs"
const host = "history.invalid"

type Query struct {
	Repo     string
	From, To time.Time
}
type Job struct{ ID, Status, Start, End, Runner string }
type Key struct{ Run, Attempt, Job int }
type DurationReason string

const InvalidInterval DurationReason = "invalid_interval"

type Observation struct {
	DurationReason DurationReason
	Repo, Workflow string
	Key            Key
	Job            Job
}
type Result struct {
	Records  []Observation
	Complete bool
	Reason   string
	Calls    int
}
type run struct {
	ID, Attempts      int
	Workflow, Created string
}
type page[T any] struct {
	Repo               string
	Run, Attempt, Page int
	Final              *bool
	Rows               *[]json.RawMessage
}

// decodeExact checks names before struct decoding can fold case or discard duplicates.
func decodeExact[T any](data []byte, dst *T) error {
	typ := reflect.TypeOf(dst).Elem()
	dec := json.NewDecoder(bytes.NewReader(data))
	open, err := dec.Token()
	if err != nil || open != json.Delim('{') {
		return fmt.Errorf("expected object")
	}
	seen := make(map[string]bool, typ.NumField())
	for dec.More() {
		token, err := dec.Token()
		name, ok := token.(string)
		if err != nil || !ok || seen[name] {
			return fmt.Errorf("invalid or duplicate field")
		}
		if _, ok := typ.FieldByName(name); !ok {
			return fmt.Errorf("unexpected field")
		}
		seen[name] = true
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return err
		}
		// Reject malformed labels before Unmarshal replaces invalid bytes with U+FFFD.
		if name == "Workflow" && !utf8.Valid(value) {
			return fmt.Errorf("invalid workflow encoding")
		}
		if bytes.Equal(value, []byte("null")) {
			return fmt.Errorf("null field")
		}
	}
	if len(seen) != typ.NumField() {
		return fmt.Errorf("missing field")
	}
	// Unmarshal also checks the closing delimiter, types, and trailing input.
	return json.Unmarshal(data, dst)
}

type Budget struct {
	Requests, Pages int
	Elapsed         time.Duration
}
type walk struct {
	ctx     context.Context
	t       http.RoundTripper
	b       Budget
	out     Result
	stopped bool
}

func (w *walk) partial(s string) {
	if w.out.Reason == "" {
		w.out.Reason = s
	}
}

func pages[T any](w *walk, path string, run, attempt int, visit func(T)) {
	for n := 1; ; n++ {
		if w.ctx.Err() != nil {
			w.partial("cancelled")
			return
		}
		if n > w.b.Pages || w.out.Calls >= w.b.Requests {
			w.partial("budget")
			return
		}
		req, err := http.NewRequestWithContext(w.ctx, "GET", fmt.Sprintf("https://%s%s?page=%d", host, path, n), nil)
		if err != nil {
			w.partial("malformed")
			return
		}
		w.out.Calls++
		resp, err := w.t.RoundTrip(req)
		if err != nil {
			w.partial("missing_page")
			return
		}
		if resp == nil || resp.Body == nil {
			w.partial("malformed")
			return
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
		resp.Body.Close()
		if resp.StatusCode == 429 || resp.StatusCode == 403 {
			w.stopped = true
			w.partial("limited_or_denied")
			return
		}
		if resp.StatusCode != 200 || err != nil || len(data) > 65536 {
			w.partial("unavailable")
			return
		}
		var p page[T]
		if decodeExact(data, &p) != nil || p.Repo != repo || p.Page != n || p.Run != run || p.Attempt != attempt || p.Rows == nil {
			w.partial("malformed")
			return
		}
		for _, raw := range *p.Rows {
			var row T
			if decodeExact(raw, &row) != nil {
				w.partial("malformed")
				continue
			}
			visit(row)
		}
		if p.Final == nil {
			w.partial("missing_final")
			return
		}
		if n >= w.b.Pages {
			w.partial("budget")
			return
		}
		if *p.Final {
			return
		}
	}
}

// ListJobAttempts collects one synthetic, bounded 30-day traversal.
func ListJobAttempts(ctx context.Context, q Query, t http.RoundTripper, retained bool, b Budget) Result {
	if t == nil {
		return Result{Reason: "missing_transport"}
	}
	if q.Repo != repo || q.From.Location() != time.UTC || q.To.Location() != time.UTC || q.To.Sub(q.From) != 30*24*time.Hour {
		return Result{Reason: "invalid_query"}
	}
	if b.Requests < 1 || b.Requests > 1000 || b.Pages < 1 || b.Pages > 1000 || b.Elapsed <= 0 || b.Elapsed > 15*time.Minute {
		return Result{Reason: "invalid_budget"}
	}
	ctx, cancel := context.WithTimeout(ctx, b.Elapsed)
	defer cancel()
	w := walk{ctx: ctx, t: t, b: b}
	runs := map[int]run{}
	badRuns := map[int]bool{}
	var order []int
	pages(&w, root, 0, 0, func(r run) {
		if r.ID < 1 || r.Attempts < 1 || r.Workflow == "" {
			w.partial("malformed")
			return
		}
		if old, ok := runs[r.ID]; ok {
			if old != r {
				w.partial("conflict")
				badRuns[r.ID] = true
			}
			return
		}
		runs[r.ID] = r
		order = append(order, r.ID)
	})
	rows := map[Key]Observation{}
	bad := map[Key]bool{}
	for _, id := range order {
		r := runs[id]
		if badRuns[id] {
			continue
		}
		for a := 1; a <= r.Attempts; a++ {
			if w.ctx.Err() != nil || w.out.Calls >= b.Requests {
				w.partial("budget")
				break
			}
			if w.stopped {
				break
			}
			path := fmt.Sprintf("%s/%d/attempts/%d/jobs", root, id, a)
			pages(&w, path, id, a, func(j Job) {
				var jid int
				if _, err := fmt.Sscan(j.ID, &jid); err != nil || jid < 1 || fmt.Sprint(jid) != j.ID {
					w.partial("malformed")
					return
				}
				k := Key{id, a, jid}
				v := Observation{Repo: repo, Workflow: r.Workflow, Key: k, Job: j}
				if old, ok := rows[k]; ok && old != v {
					bad[k] = true
					w.partial("conflict")
				}
				rows[k] = v
			})
		}
	}
	// Validate in output order so the first diagnostic is deterministic.
	keys := make([]Key, 0, len(rows))
	for k := range rows {
		if !bad[k] {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.Run != b.Run {
			return a.Run < b.Run
		}
		if a.Attempt != b.Attempt {
			return a.Attempt < b.Attempt
		}
		return a.Job < b.Job
	})
	for _, k := range keys {
		v := rows[k]
		j := v.Job
		if j.Status == "not_run" && j.Start == "" && j.End == "" {
			continue
		}
		start, err := time.Parse(time.RFC3339Nano, j.Start)
		if err != nil || !strings.HasSuffix(j.Start, "Z") {
			w.partial("unknown_start")
			continue
		}
		if j.Status != "completed" && j.Status != "running" && j.Status != "pending" && j.Status != "unknown" {
			w.partial("malformed")
			continue
		}
		if j.Runner != "linux" && j.Runner != "windows" && j.Runner != "macos" && j.Runner != "unknown" {
			w.partial("malformed")
			continue
		}
		inWindow := !start.Before(q.From) && start.Before(q.To)
		if j.End != "" {
			end, err := time.Parse(time.RFC3339Nano, j.End)
			malformedEnd := err != nil || !strings.HasSuffix(j.End, "Z")
			if !inWindow && malformedEnd {
				w.partial("malformed")
				continue
			}
			if inWindow && (malformedEnd || end.Before(start)) {
				v.DurationReason = InvalidInterval
				v.Job.End = ""
				w.partial(string(InvalidInterval))
			}
		}
		if inWindow {
			w.out.Records = append(w.out.Records, v)
		}
	}
	if !retained {
		w.partial("unknown_retention")
	}
	if ctx.Err() != nil {
		w.partial("cancelled")
	}
	if w.out.Calls >= b.Requests {
		w.partial("budget")
	}
	w.out.Complete = w.out.Reason == ""
	return w.out
}
