package main

import (
	"context"
	"errors"
	"math"
	"regexp"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

var (
	exactUTC  = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,9})?Z$`)
	errScope  = errors.New("different capture request")
	errRoster = errors.New("different retained observation")
	errRange  = errors.New("nanoseconds out of range")
)

func exactInstant(raw string, resolution time.Duration) (time.Time, error) {
	if !exactUTC.MatchString(raw) {
		return time.Time{}, errors.New("unsupported UTC syntax")
	}
	at, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, err
	}
	if resolution <= 0 || time.Second%resolution != 0 || time.Duration(at.Nanosecond())%resolution != 0 {
		return time.Time{}, errors.New("unsupported source precision")
	}
	return at, nil
}

// Four-digit calendar years fit in Unix seconds. Borrow before checking
// the scale so even a duration crossing a second boundary at MaxInt64 fits.
func exactElapsed(begin, end time.Time) (int64, error) {
	sec := end.Unix() - begin.Unix()
	ns := int64(end.Nanosecond() - begin.Nanosecond())
	if ns < 0 {
		sec--
		ns += 1e9
	}
	if sec < 0 || sec > (math.MaxInt64-ns)/1e9 {
		return 0, errRange
	}
	return sec*1e9 + ns, nil
}

func exactAdd(total, value int64) (int64, error) {
	if total < 0 || value < 0 || total > math.MaxInt64-value {
		return 0, errRange
	}
	return total + value, nil
}

type exactTotals struct {
	timed      int
	observed   int64
	retry      int64
	retryKnown bool
	full       *int64
}

// The roster is independently pinned, including the verified retry key.
// Resolution is a fixture assumption, never inferred from printed digits.
func exactCapture(request, claimed history.Query, result history.Result, roster map[history.Key]history.Observation, retry history.Key, resolution time.Duration) (exactTotals, error) {
	if claimed != request || request.From.Location() != time.UTC || request.To.Location() != time.UTC || !request.From.Before(request.To) {
		return exactTotals{}, errScope
	}
	if len(result.Records) != len(roster) {
		return exactTotals{}, errRoster
	}
	var totals exactTotals
	seen := make(map[history.Key]bool)
	for _, row := range result.Records {
		expected, ok := roster[row.Key]
		if !ok || seen[row.Key] || row.Repo != request.Repo || row != expected {
			return exactTotals{}, errRoster
		}
		seen[row.Key] = true
		begin, err := exactInstant(row.Job.Start, resolution)
		if err != nil {
			return exactTotals{}, err
		}
		if begin.Before(request.From) || !begin.Before(request.To) {
			return exactTotals{}, errScope
		}
		if row.Job.End == "" {
			continue
		}
		end, err := exactInstant(row.Job.End, resolution)
		if err != nil {
			return exactTotals{}, err
		}
		value, err := exactElapsed(begin, end)
		if err != nil {
			return exactTotals{}, err
		}
		totals.timed++
		totals.observed, err = exactAdd(totals.observed, value)
		if err != nil {
			return exactTotals{}, err
		}
		if row.Key == retry {
			totals.retryKnown = true
			totals.retry, err = exactAdd(totals.retry, value)
			if err != nil {
				return exactTotals{}, err
			}
		}
	}
	if result.Complete && result.Reason == "" && totals.timed == len(roster) {
		totals.full = &totals.observed
	}
	return totals, nil
}

func TestReaderExactScope(t *testing.T) {
	request := history.Query{
		Repo: "fixture/one",
		From: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		To:   time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	}
	from, err := exactInstant(start, time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	query := history.Query{Repo: repo, From: from, To: from.AddDate(0, 0, 30)}
	fake := new(replay)
	result := history.ListJobAttempts(context.Background(), query, fake, true, history.Budget{
		Requests: 4, Pages: 3, Elapsed: 3 * time.Second,
	})
	if result.Calls != 4 || fake.calls != 4 || fake.deliveries != 5 || result.Complete || result.Reason != string(history.InvalidInterval) {
		t.Fatalf("reader %+v, fake %+v", result, fake)
	}

	// Independent November transcript, after deduplication and invalid-end removal.
	const firstStart = "2026-11-01T00:00:00Z"
	build := history.Key{Run: 1, Attempt: 1, Job: 1}
	missing := history.Key{Run: 1, Attempt: 1, Job: 2}
	reversed := history.Key{Run: 1, Attempt: 1, Job: 3}
	retry := history.Key{Run: 1, Attempt: 2, Job: 1}
	want := make(map[history.Key]history.Observation)
	pin := func(k history.Key, id, begin, end string, reason history.DurationReason) {
		want[k] = history.Observation{
			Repo: "fixture/one", Workflow: "wf", Key: k, DurationReason: reason,
			Job: history.Job{ID: id, Status: "completed", Runner: "linux", Start: begin, End: end},
		}
	}
	pin(build, "1", firstStart, "2026-11-01T00:01:01Z", "")
	pin(missing, "2", firstStart, "", "")
	pin(reversed, "3", firstStart, "", history.InvalidInterval)
	pin(retry, "1", "2026-11-30T23:59:59Z", "2026-12-01T00:00:01Z", "")
	check := func(q history.Query, r history.Result) (exactTotals, error) {
		return exactCapture(request, q, r, want, retry, time.Second)
	}
	got, err := check(query, result)
	if err != nil || got.timed != 2 || got.observed != 63e9 || got.retry != 2e9 || got.full != nil {
		t.Fatalf("November %+v, %v", got, err)
	}

	wrong := query
	wrong.Repo = "fixture/two"
	if _, err := check(wrong, result); err != errScope {
		t.Fatalf("repository: %v", err)
	}
	for raw, delta := range map[string]time.Duration{
		"2026-12-01T00:00:00.000000001Z": time.Nanosecond,
		"2026-12-01T00:00:00.000001Z":    time.Microsecond,
	} {
		shift := query
		shift.To, err = exactInstant(raw, time.Nanosecond)
		if err != nil || !shift.To.Equal(request.To.Add(delta)) {
			t.Fatalf("shift %s: %v", raw, err)
		}
		same, err := exactCapture(shift, shift, result, want, retry, time.Second)
		if err != nil || same != got {
			t.Fatalf("shift changed totals: %+v %v", same, err)
		}
		if _, err := check(shift, result); err != errScope {
			t.Fatalf("shift %s: %v", raw, err)
		}
	}
	for name, mutate := range map[string]func(*history.Result){
		"drop untimed": func(r *history.Result) { r.Records = append(r.Records[:1], r.Records[2:]...) },
		"foreign":      func(r *history.Result) { r.Records[1].Key.Run++ },
		"duplicate":    func(r *history.Result) { r.Records[1] = r.Records[2] },
		"foreign repo": func(r *history.Result) { r.Records[0].Repo = "fixture/two" },
		"swap measured jobs": func(r *history.Result) {
			a, b := &r.Records[0], &r.Records[3]
			a.Job, b.Job = b.Job, a.Job
		},
	} {
		changed := result
		changed.Records = append([]history.Observation(nil), result.Records...)
		mutate(&changed)
		if _, err := check(query, changed); err != errRoster {
			t.Errorf("%s: %v", name, err)
		}
	}

	// Separate synthetic complete control with microsecond source clocks.
	first := want[build]
	again := want[retry]
	again.Job.End = "2026-11-30T23:59:59.750Z"
	control := func(row history.Observation, complete bool) (exactTotals, error) {
		r := history.Result{Records: []history.Observation{first, row}, Complete: complete}
		return exactCapture(request, query, r, map[history.Key]history.Observation{build: first, retry: row}, retry, time.Microsecond)
	}
	full, err := control(again, true)
	if err != nil || full.timed != 2 || full.observed != 61750000000 || full.retry != 750000000 || full.full == nil || *full.full != full.observed {
		t.Fatalf("fractional %+v, %v", full, err)
	}
	if partial, err := control(again, false); err != nil || partial.full != nil {
		t.Fatalf("partial %+v, %v", partial, err)
	}
	again.Job.End = again.Job.Start
	if zero, err := control(again, true); err != nil || zero.timed != 2 || !zero.retryKnown || zero.retry != 0 || zero.full == nil || *zero.full != 61e9 {
		t.Fatalf("zero %+v, %v", zero, err)
	}
	again.Job.End = ""
	if unknown, err := control(again, true); err != nil || unknown.retryKnown || unknown.timed != 1 || unknown.full != nil {
		t.Fatalf("unknown %+v, %v", unknown, err)
	}
	for _, pair := range [][2]string{
		{"2026-12-01T00:00:00Z", "2026-12-01T00:00:01Z"},
		{"2026-10-31T23:59:59.999999Z", firstStart},
		{"2026-11-01T00:00:00.0000000000Z", firstStart},
		{firstStart, "2026-11-01T00:00:00.0000000000Z"},
		{"2026-11-01T00:00:00.000000500Z", "2026-11-01T00:00:01Z"},
		{firstStart, "2026-11-01T00:00:00.000000500Z"},
		{"2026-11-01T00:00:00.000000500Z", "2026-11-01T00:00:01.000000500Z"},
		{firstStart, "2026-10-31T23:59:59Z"},
	} {
		again.Job.Start, again.Job.End = pair[0], pair[1]
		if _, err := control(again, true); err == nil {
			t.Errorf("accepted %v", pair)
		}
	}
}

func TestReaderExactRange(t *testing.T) {
	epoch := time.Unix(0, 0).UTC()
	for _, tc := range []struct {
		raw        string
		resolution time.Duration
		want       int64
		err        error
	}{
		{"1970-01-01T00:00:00.000001Z", time.Microsecond, 1000, nil},
		{"2262-04-11T23:47:16.854775Z", time.Microsecond, 9223372036854775000, nil},
		{"2262-04-11T23:47:16.854775807Z", time.Nanosecond, math.MaxInt64, nil},
		{"2262-04-11T23:47:16.854775808Z", time.Nanosecond, 0, errRange},
	} {
		end, err := exactInstant(tc.raw, tc.resolution)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := exactElapsed(epoch, end); err != tc.err || got != tc.want {
			t.Errorf("%s: %d, %v", tc.raw, got, err)
		}
	}
	if got, err := exactAdd(math.MaxInt64-1, 1); err != nil || got != math.MaxInt64 {
		t.Errorf("max sum: %d, %v", got, err)
	}
	if _, err := exactAdd(math.MaxInt64, 1); err != errRange {
		t.Errorf("sum overflow: %v", err)
	}
}
