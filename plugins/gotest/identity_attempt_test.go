package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCatalogAliasAcrossObservedAttempts(t *testing.T) {
	const (
		cart  = "civ_11111111111111111111111111111111"
		login = "civ_22222222222222222222222222222222"
		head  = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	)

	meta := identity{Repo: "example/widgets", Head: head, Run: "run-11", Attempt: "attempt-1"}
	path := filepath.Join(t.TempDir(), "catalog.json")
	catalog := `{
		"version":"civ-local-test-id-map.v1",
		"repo":"example/widgets",
		"head_sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"runner":"go",
		"entries":[
			{"native_id":"example/widgets:TestCart","test_id":"civ_11111111111111111111111111111111"},
			{"native_id":"example/widgets:TestUser/SYNTHETIC_PRIVATE_ARG","test_id":"civ_22222222222222222222222222222222"}
		]
	}`
	if err := os.WriteFile(path, []byte(catalog), 0600); err != nil {
		t.Fatal(err)
	}

	const (
		failure = `{"Time":"2026-01-01T00:00:01Z","Action":"fail","Package":"example/widgets","Test":"TestUser/SYNTHETIC_PRIVATE_ARG","Elapsed":0}`
		other   = `{"Time":"2026-01-01T00:00:02Z","Action":"pass","Package":"example/widgets","Test":"TestCart","Elapsed":0}`
		spoof   = `{"Time":"2026-01-01T00:00:03Z","Action":"fail","Package":"example/widgets","Test":"civ_11111111111111111111111111111111","Elapsed":0}`
		retry   = `{"Time":"2026-01-01T00:00:04Z","Action":"pass","Package":"example/widgets","Test":"TestUser/SYNTHETIC_PRIVATE_ARG","Elapsed":0}`
		pkgFail = `{"Time":"2026-01-01T00:00:05Z","Action":"fail","Package":"example/widgets","Elapsed":0}`
	)
	type observation struct {
		id      string
		attempt int
		result  string
	}
	for _, tc := range []struct {
		job  string
		rows []string
		want []observation
	}{
		{"attempt-1", []string{failure, other, spoof, retry, pkgFail}, []observation{
			{login, 1, "failed"}, {cart, 1, "passed"}, {login, 2, "passed"},
		}},
		{"attempt-2", []string{failure, pkgFail}, []observation{{login, 1, "failed"}}},
	} {
		t.Run(tc.job, func(t *testing.T) {
			job := meta
			job.Attempt = tc.job
			var report bytes.Buffer
			o := observer{identity: job, ids: loadIDs(path, job), out: &report, counts: make(map[string]int)}
			stream := []byte(strings.Join(tc.rows, "\n") + "\n")
			if n, err := o.Write(stream); err != nil || n != len(stream) || o.err != nil {
				t.Fatalf("observer consumed %d/%d bytes, write error %v, observer error %v", n, len(stream), err, o.err)
			}
			for _, private := range []string{"SYNTHETIC_PRIVATE_ARG", "TestUser", "TestCart", "native_id"} {
				if strings.Contains(report.String(), private) {
					t.Fatal("verification output exposed a fixture selector or catalog field")
				}
			}

			lines := strings.Split(strings.TrimSuffix(report.String(), "\n"), "\n")
			if len(lines) != len(tc.want) {
				t.Fatalf("got %d event lines, want %d", len(lines), len(tc.want))
			}
			for i, line := range lines {
				var got event
				if err := json.Unmarshal([]byte(line), &got); err != nil {
					t.Fatal(err)
				}
				if got.identity != job || got.Runner != "go" || got.Version != "test-events.v1" {
					t.Fatalf("event %d has incorrect scope or envelope", i)
				}
				if actual := (observation{got.Test, got.AttemptNumber, got.Result}); actual != tc.want[i] {
					t.Fatalf("event %d got %+v, want %+v", i, actual, tc.want[i])
				}
				var fields map[string]json.RawMessage
				if err := json.Unmarshal([]byte(line), &fields); err != nil {
					t.Fatal(err)
				}
				if _, present := fields["coverage"]; present {
					t.Fatalf("event %d includes coverage without a measurement", i)
				}
			}
		})
	}
}
