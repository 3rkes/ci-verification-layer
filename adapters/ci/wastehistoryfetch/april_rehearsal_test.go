package wastehistoryfetch_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	fetch "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type aprilScope struct{ Repository, Start, End string }
type aprilCapture struct {
	aprilScope
	Pages []struct {
		Cursor    string
		Next      *string
		Exhausted bool
		Jobs      []struct {
			Workflow, Run, ID, Started string
			Attempt                    int
			Seconds                    *int
		}
	}
}
type aprilEvidence struct {
	Retention struct {
		aprilScope
		Retained bool
	}
	Roster struct {
		aprilScope
		Jobs []string
	}
}

func aprilFixture(t *testing.T) (aprilCapture, aprilEvidence) {
	t.Helper()
	const dir = "../wastetimingcapturerehearsal/"
	data, err := exec.Command("node", dir+"capture.mjs").Output()
	if err != nil {
		t.Fatal(err)
	}
	var c aprilCapture
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(dir + "evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var e aprilEvidence
	if err := json.Unmarshal(data, &e); err != nil {
		t.Fatal(err)
	}
	scope := aprilScope{"synthetic/rehearsal", "2026-04-01T00:00:00Z", "2026-05-01T00:00:00Z"}
	if c.aprilScope != scope || e.Retention.aprilScope != scope || e.Roster.aprilScope != scope || !e.Retention.Retained {
		t.Fatal("April evidence scope or retention changed")
	}
	roster := []string{"audit/a1/1/scan", "build/b1/1/compile", "build/b1/1/lint", "build/b1/2/compile", "build/b1/2/lint", "check/c1/1/unit"}
	if !reflect.DeepEqual(e.Roster.Jobs, roster) {
		t.Fatalf("April roster: %v", e.Roster.Jobs)
	}
	if len(c.Pages) != 4 || len(c.Pages[3].Jobs) != 0 || !c.Pages[3].Exhausted || c.Pages[3].Next != nil {
		t.Fatal("missing empty exhaustion page")
	}
	for i, name := range []string{"first", "second", "third", "last"} {
		p := c.Pages[i]
		if p.Cursor != name || i < 3 && (p.Exhausted || p.Next == nil || *p.Next != c.Pages[i+1].Cursor) {
			t.Fatalf("unexpected cursor at page %d", i)
		}
	}
	return c, e
}

func aprilTime(t *testing.T, s string) time.Time {
	t.Helper()
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// Translate the symbolic identities into the reader's fixture/one namespace.
// Keep all deliveries, including the May boundary, for the reader to decide.
func readApril(t *testing.T, c aprilCapture, retained bool) fetch.Result {
	t.Helper()
	keys := map[string]fetch.Key{
		"build/b1/1/compile": {1, 1, 1}, "build/b1/1/lint": {1, 1, 2},
		"build/b1/2/compile": {1, 2, 1}, "build/b1/2/lint": {1, 2, 2},
		"check/c1/1/unit": {2, 1, 1}, "audit/a1/1/scan": {3, 1, 1},
		"check/c2/1/unit": {4, 1, 1},
	}
	type attempt struct{ run, number int }
	jobs := map[attempt][]fetch.Job{}
	workflows := map[int]string{}
	seen := map[string]bool{}
	for _, p := range c.Pages {
		for _, j := range p.Jobs {
			name := fmt.Sprintf("%s/%s/%d/%s", j.Workflow, j.Run, j.Attempt, j.ID)
			k, ok := keys[name]
			if !ok || j.Seconds == nil {
				t.Fatalf("unmapped or unmeasured job %s", name)
			}
			seen[name] = true
			workflows[k.Run] = j.Workflow
			if k.Run == 4 && j.Started != c.End {
				t.Fatal("exclusive boundary moved")
			}
			end := aprilTime(t, j.Started).Add(time.Duration(*j.Seconds) * time.Second)
			a := attempt{k.Run, k.Attempt}
			jobs[a] = append(jobs[a], fetch.Job{ID: fmt.Sprint(k.Job), Status: "completed", Runner: "linux", Start: j.Started, End: end.Format(time.RFC3339)})
		}
	}
	if len(seen) != len(keys) {
		t.Fatalf("missing fixture identity: %v", seen)
	}
	tr := transport{}
	put := func(path string, r, a, n int, final bool, rows any) {
		data, err := json.Marshal(struct {
			Repo               string
			Run, Attempt, Page int
			Final              bool
			Rows               any
		}{repo, r, a, n, final, rows})
		if err != nil {
			t.Fatal(err)
		}
		tr[fmt.Sprintf("%s?page=%d", path, n)] = reply{200, string(data)}
	}
	put(root, 0, 0, 1, false, []run{{1, 2, workflows[1], c.Start}, {2, 1, workflows[2], c.Start}, {3, 1, workflows[3], c.Start}, {4, 1, workflows[4], c.Start}})
	put(root, 0, 0, 2, c.Pages[3].Exhausted, []run{})
	for a, rows := range jobs {
		path := fmt.Sprintf("%s/%d/attempts/%d/jobs", root, a.run, a.number)
		put(path, a.run, a.number, 1, true, rows)
	}
	q := fetch.Query{Repo: repo, From: aprilTime(t, c.Start), To: aprilTime(t, c.End)}
	return fetch.ListJobAttempts(context.Background(), q, tr, retained, fetch.Budget{Requests: 12, Pages: 5, Elapsed: time.Second})
}

func TestAprilRehearsalRosterAndRedelivery(t *testing.T) {
	c, e := aprilFixture(t)
	got := readApril(t, c, e.Retention.Retained)
	want := []struct {
		key             fetch.Key
		workflow, start string
		seconds         int
	}{
		{fetch.Key{1, 1, 1}, "build", "2026-04-01T00:00:00Z", 60},
		{fetch.Key{1, 1, 2}, "build", "2026-04-01T00:00:00Z", 25},
		{fetch.Key{1, 2, 1}, "build", "2026-04-02T01:00:00Z", 30},
		{fetch.Key{1, 2, 2}, "build", "2026-04-02T01:00:00Z", 10},
		{fetch.Key{2, 1, 1}, "check", "2026-04-16T00:00:00Z", 45},
		{fetch.Key{3, 1, 1}, "audit", "2026-04-30T23:59:59Z", 0},
	}
	if !got.Complete || got.Reason != "" || len(got.Records) != len(want) {
		t.Fatalf("April traversal: %+v", got)
	}
	var gross, retry time.Duration
	for i, w := range want {
		r := got.Records[i]
		d := aprilTime(t, r.Job.End).Sub(aprilTime(t, r.Job.Start))
		if r.Repo != repo || r.Workflow != w.workflow || r.Key != w.key || r.Job.ID != fmt.Sprint(w.key.Job) || r.Job.Start != w.start || r.DurationReason != "" || d != time.Duration(w.seconds)*time.Second {
			t.Fatalf("record %d: %+v, want %+v", i, r, w)
		}
		gross += d
		if r.Key.Attempt > 1 {
			retry += d
		}
	}
	if gross != 170*time.Second || retry != 40*time.Second {
		t.Fatalf("gross %v, retry %v", gross, retry)
	}
	if len(c.Pages[0].Jobs) != 2 || len(c.Pages[1].Jobs) != 3 || !reflect.DeepEqual(c.Pages[0].Jobs[0], c.Pages[1].Jobs[0]) {
		t.Fatal("missing compile redelivery")
	}
	c.Pages[1].Jobs = c.Pages[1].Jobs[1:]
	if once := readApril(t, c, e.Retention.Retained); !reflect.DeepEqual(once, got) {
		t.Fatalf("without duplicate: %+v, with duplicate: %+v", once, got)
	}
}

func TestAprilRehearsalCompleteness(t *testing.T) {
	c, e := aprilFixture(t)
	full := readApril(t, c, e.Retention.Retained)
	if !full.Complete || len(full.Records) != 6 {
		t.Fatalf("complete case: %+v", full)
	}
	for _, tc := range []struct {
		name                string
		retained, exhausted bool
		reason              string
	}{
		{"no_retention", false, true, "unknown_retention"},
		{"no_exhaustion", true, false, "missing_page"},
		{"neither", false, false, "missing_page"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.Pages[3].Exhausted = tc.exhausted
			got := readApril(t, c, tc.retained)
			if got.Complete || got.Reason != tc.reason || !reflect.DeepEqual(got.Records, full.Records) {
				t.Fatalf("partial traversal: %+v", got)
			}
		})
	}
}
