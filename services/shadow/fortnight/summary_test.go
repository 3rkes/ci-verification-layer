package fortnight

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

const repo = "shadow-fixtures/launch-summary"

func instant(t *testing.T, value string) time.Time {
	t.Helper()
	stamp, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatal(err)
	}
	return stamp
}

func fixture(t *testing.T) ([]Decision, []Receipt) {
	t.Helper()
	const dir = "../testdata/launch-summary/"
	f, err := os.Open(dir + "decisions.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var decisions []Decision
	for _, row := range records[1:] {
		decisions = append(decisions, Decision{Key{repo, row[1], row[3], row[2]}, instant(t, row[0]), []string{row[4]}})
	}
	data, err := os.ReadFile(dir + "reports.json")
	if err != nil {
		t.Fatal(err)
	}
	var reports []struct {
		Decision, PR, Head, Run string
		Number int `json:"run_attempt,string"`
		Received []string
		Results [][]json.RawMessage
	}
	if err := json.Unmarshal(data, &reports); err != nil {
		t.Fatal(err)
	}
	var receipts []Receipt
	for _, report := range reports {
		run := Run{Key{repo, report.PR, report.Head, report.Decision}, "pytest", report.Run, report.Number}
		var attempts []Attempt
		for _, row := range report.Results {
			var a Attempt
			for i, target := range []any{&a.Test, &a.Number, &a.Outcome, &a.Classification} {
				if err := json.Unmarshal(row[i], target); err != nil {
					t.Fatal(err)
				}
			}
			attempts = append(attempts, a)
		}
		for _, date := range report.Received {
			receipts = append(receipts, Receipt{run, instant(t, date), true, true, attempts})
		}
	}
	return decisions, receipts
}

func TestHandCheckedSnapshots(t *testing.T) {
	ds, rs := fixture(t)
	start := instant(t, "2026-12-01T00:00:00Z")
	end := start.Add(14*24*time.Hour)
	for i, asOf := range []time.Time{end, end.Add(12*time.Hour)} {
		s, err := Aggregate(repo, start, end, asOf, ds, rs)
		if err != nil {
			t.Fatal(err)
		}
		prs := []string{"101", "102"}
		wantIncomplete := []Key{ds[1].Key, ds[3].Key}
		if !reflect.DeepEqual(s.ComparedPRs, prs[:i+1]) || !reflect.DeepEqual(s.WindowPRs, []string{"101","102","103"}) || !reflect.DeepEqual(s.Incomplete, wantIncomplete[i:]) {
			t.Fatalf("snapshot %d coverage: %+v", i, s)
		}
		want := []Miss{
			{rs[0].Run, Attempt{"retry","failed","flaky",1,nil}},
			{rs[0].Run, Attempt{"retry","failed","flaky",2,nil}},
			{rs[2].Run, Attempt{"ledger","errored","unknown",1,nil}},
		}
		if !reflect.DeepEqual(s.Misses, want[:2+i]) || s.EstimatedWouldSaveMinutes != nil || s.MeasuredSavedMinutes != nil || s.Confidence != "unknown" {
			t.Fatalf("snapshot %d accounting: %+v", i, s)
		}
	}
}

func TestDurationAndEvidence(t *testing.T) {
	ds, rs := fixture(t)
	d, r := ds[0], rs[0]
	end := d.At.Add(14*24*time.Hour)
	duration := 30*time.Second
	for i := range r.Attempts {
		r.Attempts[i].Duration = &duration
	}
	for _, change := range []func(*Receipt){
		func(r *Receipt){ r.Repo = "other" },
		func(r *Receipt){ r.Decision = "other" },
		func(r *Receipt){ r.PR = "other" },
		func(r *Receipt){ r.Head = "other" },
		func(r *Receipt){ r.Verified = false },
	} {
		bad := r
		change(&bad)
		s, err := Aggregate(repo, d.At, end, end, ds[:1], []Receipt{bad})
		if err != nil || len(s.Misses) != 0 || !s.MissCountIsLowerBound || len(s.Incomplete) != 1 || len(s.ComparedPRs) != 0 || s.EstimatedWouldSaveMinutes != nil {
			t.Fatalf("unexpected comparison: %+v %v", s, err)
		}
	}
	s, err := Aggregate(repo, d.At, end, end, ds[:1], []Receipt{r,r})
	if err != nil || s.EstimatedWouldSaveMinutes == nil || *s.EstimatedWouldSaveMinutes != 1.5 || s.ObservedOmittedMinutes != 1.5 || len(s.Misses) != 2 {
		t.Fatalf("duration accounting: %+v %v", s, err)
	}
	conflict := r
	conflict.Attempts = r.Attempts[:1]
	if _, err := Aggregate(repo, d.At, end, end, ds[:1], []Receipt{r,conflict}); err == nil {
		t.Fatal("accepted conflicting complete deliveries")
	}
}

func TestPartialThenComplete(t *testing.T) {
	ds, rs := fixture(t)
	full := rs[0]
	duration := 30 * time.Second
	for i := range full.Attempts {
		full.Attempts[i].Duration = &duration
	}
	partial := full
	partial.Complete = false
	partial.Attempts = full.Attempts[1:2]
	end := ds[0].At.Add(14 * 24 * time.Hour)
	full.At = end.Add(time.Hour)
	want := []Miss{
		{full.Run, Attempt{"retry","failed","flaky",1,&duration}},
		{full.Run, Attempt{"retry","failed","flaky",2,&duration}},
	}
	for _, receipts := range [][]Receipt{{partial,partial,full}, {full,partial,partial}} {
		s, err := Aggregate(repo, ds[0].At, end, end, ds[:1], receipts)
		if err != nil || !s.MissCountIsLowerBound || !reflect.DeepEqual(s.Misses, want[:1]) ||
			len(s.ComparedPRs) != 0 || !reflect.DeepEqual(s.Incomplete, []Key{ds[0].Key}) ||
			s.EstimatedWouldSaveMinutes != nil || s.ObservedOmittedMinutes != 0 {
			t.Fatalf("partial snapshot: %+v %v", s, err)
		}
		s, err = Aggregate(repo, ds[0].At, end, full.At, ds[:1], receipts)
		if err != nil || s.MissCountIsLowerBound || !reflect.DeepEqual(s.Misses, want) ||
			!reflect.DeepEqual(s.ComparedPRs, []string{"101"}) || len(s.Incomplete) != 0 ||
			s.EstimatedWouldSaveMinutes == nil || *s.EstimatedWouldSaveMinutes != 1.5 {
			t.Fatalf("complete snapshot: %+v %v", s, err)
		}
	}
}
