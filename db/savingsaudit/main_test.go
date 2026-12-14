package main

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func fixture(t *testing.T) Fixture {
	t.Helper()
	b, err := os.ReadFile("testdata/synthetic.json")
	if err != nil {
		t.Fatal(err)
	}
	var f Fixture
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}
func invoke(t *testing.T, f Fixture, repo string) ([]byte, error) {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = run([]string{repo}, bytes.NewReader(b), &out)
	return out.Bytes(), err
}
func TestExport(t *testing.T) {
	f := fixture(t)
	f.Decisions = append(f.Decisions, f.Decisions[0])
	for _, repo := range []string{"demo/a", "demo/b"} {
		b, err := invoke(t, f, repo)
		if err != nil {
			t.Fatal(err)
		}
		var out Report
		if err = json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		if out.Repo != repo || !out.Synthetic || out.MillisPerMinute != 60000 || len(out.Rows) != 2 {
			t.Fatal(out)
		}
		for i, r := range out.Rows {
			d := r.Decision
			if d.ID != []string{"a", "b"}[i] || d.Repo != repo || d.Reason == "" || r.Provenance != []string{"measured", "estimated"}[i] {
				t.Fatal(r)
			}
			for j, side := range [][]Event{r.Baseline, r.Candidate} {
				ids := [][]string{d.Baseline, d.Candidate}[j]
				if len(ids) != len(side) {
					t.Fatal(ids, side)
				}
				var sum int64
				for _, e := range side {
					if e.Repo != repo || !slices.Contains(ids, e.ID) || e.Comparison != d.Comparison || !slices.ContainsFunc(f.Events, func(src Event) bool {
						return src.Repo == repo && src.ID == e.ID && src.Run == e.Run && src.Attempt == e.Attempt && src.Kind == e.Kind && *src.Millis == *e.Millis
					}) {
						t.Fatal(e)
					}
					sum += *e.Millis
				}
				if sum != []int64{r.BaselineMillis, r.CandidateMillis}[j] {
					t.Fatal(r)
				}
			}
			if r.SavedMillis != r.BaselineMillis-r.CandidateMillis || r.SavedMillis != map[string]int64{"demo/a": 80000, "demo/b": 70000}[repo] {
				t.Fatal(r)
			}
		}
		slices.Reverse(f.Events)
		slices.Reverse(f.Decisions)
		for _, d := range f.Decisions {
			slices.Reverse(d.Candidate)
		}
		again, err := invoke(t, f, repo)
		if err != nil || !bytes.Equal(b, again) {
			t.Fatalf("unstable export: %v", err)
		}
	}
}
func TestRefusal(t *testing.T) {
	for name, mutate := range map[string]func(*Fixture){
		"missing source":          func(f *Fixture) { f.Events = f.Events[1:] },
		"missing duration":        func(f *Fixture) { f.Events[0].Millis = nil },
		"conflicting ID":          func(f *Fixture) { e := f.Events[0]; e.Run = "different"; f.Events = append(f.Events, e) },
		"conflicting attempt":     func(f *Fixture) { e := f.Events[0]; e.ID = "other"; f.Events = append(f.Events, e) },
		"conflicting decision":    func(f *Fixture) { d := f.Decisions[0]; d.Reason = "other"; f.Decisions = append(f.Decisions, d) },
		"no reason":               func(f *Fixture) { f.Decisions[0].Reason = "" },
		"incompatible baseline":   func(f *Fixture) { f.Events[0].Comparison = "other" },
		"unlisted retry":          func(f *Fixture) { f.Decisions[0].Candidate = f.Decisions[0].Candidate[:1] },
		"missing earlier attempt": func(f *Fixture) { f.Events[2].Attempt = 3 },
		"double count":            func(f *Fixture) { d := f.Decisions[0]; d.ID = "duplicate"; f.Decisions = append(f.Decisions, d) },
		"foreign-only source":     func(f *Fixture) { f.Events[0].Repo = "demo/c" },
	} {
		t.Run(name, func(t *testing.T) {
			f := fixture(t)
			mutate(&f)
			out, err := invoke(t, f, "demo/a")
			if err == nil || len(out) != 0 {
				t.Fatalf("expected refusal, got %s %v", out, err)
			}
		})
	}
}

func TestNegativeSavings(t *testing.T) {
	f := fixture(t)
	duration := int64(140000)
	f.Events[2].Millis = &duration
	out, err := invoke(t, f, "demo/a")
	if err != nil {
		t.Fatal(err)
	}
	var report Report
	if err = json.Unmarshal(out, &report); err != nil {
		t.Fatal(err)
	}
	if got := report.Rows[0].SavedMillis; got != -50000 {
		t.Fatalf("saved milliseconds = %d", got)
	}
}

func TestMissingFinalRetry(t *testing.T) {
	for _, side := range []string{"baseline", "candidate"} {
		t.Run(side, func(t *testing.T) {
			f := fixture(t)
			d := &f.Decisions[0]
			ids := &d.Candidate
			if side == "baseline" {
				ids = &d.Baseline
				e := f.Events[0]
				e.ID += "-retry"
				e.Attempt = 2
				f.Events = append(f.Events, e)
				*ids = append(*ids, e.ID)
				d.ExpectedBaselineAttempts = 2
			}
			if _, err := invoke(t, f, d.Repo); err != nil {
				t.Fatal(err)
			}
			final := (*ids)[len(*ids)-1]
			*ids = (*ids)[:len(*ids)-1]
			f.Events = slices.DeleteFunc(f.Events, func(e Event) bool { return e.Repo == d.Repo && e.ID == final })
			out, err := invoke(t, f, d.Repo)
			if err == nil || len(out) != 0 {
				t.Fatalf("incomplete run emitted %q, error %v", out, err)
			}
		})
	}
}
func TestExportPreservesSourceOrder(t *testing.T) {
	f := fixture(t)
	d := &f.Decisions[0]
	e := f.Events[0]
	e.ID += "-retry"
	e.Attempt = 2
	f.Events = append(f.Events, e)
	d.ExpectedBaselineAttempts = 2
	d.Baseline = append([]string{e.ID}, d.Baseline...)
	slices.Reverse(d.Candidate)
	baseline, candidate := slices.Clone(d.Baseline), slices.Clone(d.Candidate)
	if _, err := export(d.Repo, f); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(d.Baseline, baseline) || !slices.Equal(d.Candidate, candidate) {
		t.Fatal("export modified caller's source order")
	}
}
