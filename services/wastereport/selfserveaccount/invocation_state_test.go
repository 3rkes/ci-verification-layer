package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAccountingFailureDiscardsInvocationState(t *testing.T) {
	h, _ := fixtures(t)
	first := h.Jobs[0]
	// Keep both observations in one group so map iteration cannot put
	// the failure before the first valid observation in reconcile.
	bad := first
	bad.Status = "invalid"
	failed := h
	failed.Jobs = []job{first, bad}
	labels := allocations{scope: h.scope, Jobs: []allocation{{identity: first.identity, Kind: "fixed"}}}

	invoke := func(historyInput history, allocationInput allocations) (string, error) {
		t.Helper()
		dir := t.TempDir()
		write := func(name string, input any) string {
			t.Helper()
			path := filepath.Join(dir, name)
			data, err := json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			return path
		}
		args := []string{write("history.json", historyInput), write("allocations.json", allocationInput)}
		var out bytes.Buffer
		err := run(args, &out)
		return out.String(), err
	}

	for _, repo := range []string{"another-synthetic", h.Repo} {
		t.Run(repo, func(t *testing.T) {
			next := h
			next.Repo = repo
			next.Jobs = []job{first}
			next.Jobs[0].Repo = repo
			// Reuse the job identifiers without the failed call's fixed label.
			unlabeled := allocations{scope: next.scope, Jobs: []allocation{}}
			want, err := invoke(next, unlabeled)
			if err != nil {
				t.Fatal(err)
			}
			var clean report
			if err := json.Unmarshal([]byte(want), &clean); err != nil {
				t.Fatal(err)
			}
			if clean.Repo != repo || clean.Measured != 1 || clean.Minutes["unassigned"] != "2" {
				t.Fatalf("unexpected clean report: %+v", clean)
			}

			out, err := invoke(failed, labels)
			if err == nil || err.Error() != "invalid history status" || out != "" {
				t.Fatalf("expected second-row status error and no report, got %v and %q", err, out)
			}
			got, err := invoke(next, unlabeled)
			if err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Fatalf("after failure:\n%s\nclean invocation:\n%s", got, want)
			}
		})
	}
}
