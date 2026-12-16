package wastehistoryrunadmission_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"

	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type run struct {
	ID, Attempts      int
	Workflow, Created string
}

func TestReaderRunAdmission(t *testing.T) {
	const created = "2026-01-12T00:00:00Z"
	middle := run{22, 1, "build", created}
	for _, tc := range []struct {
		name       string
		breakField func(*run)
	}{
		{"zero_id", func(r *run) { r.ID = 0 }},
		{"negative_id", func(r *run) { r.ID = -1 }},
		{"zero_attempts", func(r *run) { r.Attempts = 0 }},
		{"negative_attempts", func(r *run) { r.Attempts = -1 }},
		{"empty_workflow", func(r *run) { r.Workflow = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := middle
			tc.breakField(&bad)
			t.Run("malformed", func(t *testing.T) { checkWalk(t, bad, false) })
			t.Run("repaired", func(t *testing.T) { checkWalk(t, middle, true) })
		})
	}
}

func checkWalk(t *testing.T, middle run, complete bool) {
	t.Helper()
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	runs := []run{{11, 1, "lint", "2026-01-11T00:00:00Z"}, middle, {33, 1, "test", "2026-01-13T00:00:00Z"}}
	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const list = root + "?page=1"
	type record struct {
		workflow string
		key      history.Key
	}
	want := []record{{"lint", history.Key{Run: 11, Attempt: 1, Job: 101}}}
	reason := "malformed"
	if complete {
		reason = ""
		want = append(want, record{"build", history.Key{Run: 22, Attempt: 1, Job: 202}})
	}
	want = append(want, record{"test", history.Key{Run: 33, Attempt: 1, Job: 303}})
	wantCalls := []string{list}
	pages := map[string]any{list: map[string]any{"Repo": query.Repo, "Run": 0, "Attempt": 0, "Page": 1, "Final": true, "Rows": runs}}
	for _, item := range want {
		k := item.key
		url := fmt.Sprintf("%s/%d/attempts/1/jobs?page=1", root, k.Run)
		wantCalls = append(wantCalls, url)
		job := history.Job{ID: fmt.Sprint(k.Job), Status: "completed", Start: "2026-01-14T00:00:00Z", End: "2026-01-14T00:01:00Z", Runner: "linux"}
		pages[url] = map[string]any{"Repo": query.Repo, "Run": k.Run, "Attempt": 1, "Page": 1, "Final": true, "Rows": []history.Job{job}}
	}
	var calls []string
	rt := transport(func(r *http.Request) (*http.Response, error) {
		call := r.Method + " " + r.URL.String()
		calls = append(calls, call)
		page, ok := pages[call]
		if !ok {
			return nil, fmt.Errorf("unexpected request %s", call)
		}
		body, err := json.Marshal(page)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})
	got := history.ListJobAttempts(context.Background(), query, rt, true, history.Budget{Requests: 100, Pages: 100, Elapsed: time.Minute})
	if got.Complete != complete || got.Reason != reason {
		t.Errorf("complete=%v reason=%q, want %v %q", got.Complete, got.Reason, complete, reason)
	}
	if got.Calls != len(calls) || !slices.Equal(calls, wantCalls) {
		t.Errorf("reported %d calls, observed %q, want %q", got.Calls, calls, wantCalls)
	}
	var records []record
	for _, obs := range got.Records {
		records = append(records, record{obs.Workflow, obs.Key})
	}
	if !slices.Equal(records, want) {
		t.Errorf("records=%+v, want %+v", records, want)
	}
}
