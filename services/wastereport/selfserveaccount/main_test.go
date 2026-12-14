package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func fixtures(t *testing.T) (history, allocations) {
	t.Helper()
	var h history
	var a allocations
	if err := readFile("fixtures/history.json", &h); err != nil {
		t.Fatal(err)
	}
	if err := readFile("fixtures/allocations.json", &a); err != nil {
		t.Fatal(err)
	}
	return h, a
}
func calculate(t *testing.T, h history, a allocations) report {
	t.Helper()
	r, err := account(h, a)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func TestOfflineReport(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"fixtures/history.json", "fixtures/allocations.json"}, &out); err != nil {
		t.Fatal(err)
	}
	var r report
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"assigned": "5", "fixed": "2", "unassigned": "5/2", "observed": "19/2"}
	if !reflect.DeepEqual(r.Minutes, want) || r.Measured != 4 || r.Missing != 1 || r.Cost != nil || r.Full != nil || !reflect.DeepEqual(r.Gaps, map[string]string{"2026-11-02": "partial"}) {
		t.Fatalf("%+v", r)
	}
}
func TestCoverageIndependentOfTiming(t *testing.T) {
	h, a := fixtures(t)
	h.Coverage["2026-11-02"] = "complete"
	if calculate(t, h, a).Full != nil {
		t.Fatal("missing duration reported as complete")
	}
	h.Jobs[4].End = h.Jobs[4].Start
	r := calculate(t, h, a)
	if r.Full == nil || *r.Full != "19/2" || r.Measured != 5 {
		t.Fatalf("%+v", r)
	}
	delete(h.Coverage, "2026-11-02")
	if calculate(t, h, a).Full != nil {
		t.Fatal("missing coverage reported as complete")
	}
}
func TestCompatibleAndConflictingRedelivery(t *testing.T) {
	h, a := fixtures(t)
	row := h.Jobs[0]
	row.End = nil
	row.Status = "running"
	h.Jobs = append([]job{row}, h.Jobs...)
	if calculate(t, h, a).Minutes["fixed"] != "2" {
		t.Fatal("lost terminal observation")
	}
	row = h.Jobs[1]
	row.End = row.Start
	h.Jobs = append(h.Jobs, row)
	r := calculate(t, h, a)
	if r.Conflicts != 1 || r.Minutes["fixed"] != "0" {
		t.Fatalf("%+v", r)
	}
}
func TestRejectForeignScope(t *testing.T) {
	h, a := fixtures(t)
	a.Repo = "foreign"
	if _, err := account(h, a); err == nil {
		t.Fatal("accepted foreign allocations")
	}
}
func TestIndependentContractSnapshot(t *testing.T) {
	var transcript struct {
		Request scope
		Calls   []struct{ Result struct{ Records []job } }
	}
	if err := readFile("../../../api/history/transcript.json", &transcript); err != nil {
		t.Fatal(err)
	}
	h := history{scope: transcript.Request}
	for _, call := range transcript.Calls {
		h.Jobs = append(h.Jobs, call.Result.Records...)
	}
	r := calculate(t, h, allocations{scope: h.scope, Jobs: []allocation{}})
	if r.Minutes["unassigned"] != "21/20" || r.Measured != 2 || r.Missing != 2 || len(r.Gaps) != 30 {
		t.Fatalf("%+v", r)
	}
}
