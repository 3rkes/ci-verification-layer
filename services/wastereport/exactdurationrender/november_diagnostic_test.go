package exactdurationrender

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

// Handwritten before the projection. Illustrative private bytes only (#1812),
// independent of native views and any future shared format (#1810).
const (
	wantNovemberScope       = "SYNTHETIC r [2026-11-01T00:00:00Z,2026-12-01T00:00:00Z)\n"
	wantNovemberBoth        = wantNovemberScope +
		"timed 2/4; observed 63 s; retry 2 s\ntraversal partial; priced 0/4; full duration unknown; billing unknown\n"
	wantNovemberNoTraversal = wantNovemberScope +
		"timed 2/4; observed 63 s; retry 2 s\ntraversal unknown; priced 0/4; full duration unknown; billing unknown\n"
	wantNovemberNoLabels    = wantNovemberScope +
		"timed 2/4; observed 63 s; retry 2 s\ntraversal partial; priced unknown; full duration unknown; billing unknown\n"
	wantNovemberTiming      = wantNovemberScope +
		"timed 2/4; observed 63 s; retry 2 s\ntraversal unknown; priced unknown; full duration unknown; billing unknown\n"
	wantNovemberUnverified  = wantNovemberScope +
		"timed 2/4; observed 63 s; retry unknown\ntraversal partial; priced 0/4; full duration unknown; billing unknown\n"
	wantNovemberZero        = wantNovemberScope +
		"timed 1/1; observed 7 s; retry 0 s\ntraversal unknown; priced 0/1; full duration unknown; billing unknown\n"
	wantNovemberNoClass     = wantNovemberScope +
		"timed 1/1; observed 7 s; retry unknown\ntraversal unknown; priced 0/1; full duration unknown; billing unknown\n"
)

const novemberCall = "private-synthetic"

func novemberWindow() evidenceScope {
	return evidenceScope{"r",
		time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
}

type novemberStatus struct {
	key   executionKey
	state string
}

func novemberInputs() (typedEvidence, []membership, []executionKey, []novemberStatus) {
	at := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	in := typedEvidence{evidenceV1, novemberWindow(), time.Second, []observation{
		{membership{executionKey{"r", "old", "first", "build"}, originalJob}, at, measured(61)},
		{membership{executionKey{"r", "old", "second", "build"}, retriedJob}, at, measured(2)},
		{membership{executionKey{"r", "old", "first", "missing"}, originalJob}, at, nil},
		{membership{executionKey{"r", "old", "first", "reversed"}, originalJob}, at, nil},
	}}
	roster := []membership{
		{executionKey{"r", "old", "first", "build"}, originalJob},
		{executionKey{"r", "old", "first", "missing"}, originalJob},
		{executionKey{"r", "old", "first", "reversed"}, originalJob},
		{executionKey{"r", "old", "second", "build"}, retriedJob},
	}
	walk := []executionKey{
		{"r", "old", "first", "missing"},
		{"r", "old", "first", "build"},
		{"r", "old", "second", "build"},
		{"r", "old", "first", "reversed"},
	}
	labels := []novemberStatus{
		{executionKey{"r", "old", "second", "build"}, "unpriced"},
		{executionKey{"r", "old", "first", "missing"}, "unpriced"},
		{executionKey{"r", "old", "first", "reversed"}, "unpriced"},
		{executionKey{"r", "old", "first", "build"}, "unpriced"},
	}
	return in, roster, walk, labels
}

type novemberStart struct {
	key executionKey
	at  time.Time
}

func novemberStarts() []novemberStart {
	at := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	return []novemberStart{
		{executionKey{"r", "old", "first", "build"}, at},
		{executionKey{"r", "old", "first", "missing"}, at},
		{executionKey{"r", "old", "first", "reversed"}, at},
		{executionKey{"r", "old", "second", "build"}, at},
	}
}

// Each proof has its own binding. Only common failures suppress the buffer.
func novemberDiagnostic(dst *bytes.Buffer, call string, in typedEvidence,
	trusted []novemberStart, roster []membership,
	walkCall string, walkScope evidenceScope, traversal string, walk []executionKey,
	labelCall string, labelScope evidenceScope, labels []novemberStatus,
) {
	scope := novemberWindow()
	if call != novemberCall || len(trusted) == 0 || len(trusted) != len(in.rows) {
		return
	}
	starts := make(map[executionKey]time.Time)
	for _, witness := range trusted {
		starts[witness.key] = witness.at
	}
	for _, row := range in.rows {
		if at, ok := starts[row.key]; !ok || at != row.start {
			return
		}
	}
	totals, err := assessEvidence(in, scope, roster)
	if err != nil {
		return
	}

	matches := func(keys []executionKey) bool {
		seen := make(map[executionKey]bool)
		for _, key := range keys {
			if _, ok := starts[key]; !ok || seen[key] {
				return false
			}
			seen[key] = true
		}
		return len(seen) == len(starts)
	}
	progress := "unknown"
	if walkCall == call && walkScope == scope && traversal == "partial" && matches(walk) {
		progress = traversal
	}
	priced := "unknown"
	if labelCall == call && labelScope == scope {
		var unpriced []executionKey
		for _, label := range labels {
			if label.state != "unpriced" {
				unpriced = nil
				break
			}
			unpriced = append(unpriced, label.key)
		}
		if matches(unpriced) {
			priced = fmt.Sprintf("0/%d", totals.rows)
		}
	}
	seconds := func(value *int64) string {
		if value == nil {
			return "unknown"
		}
		return fmt.Sprintf("%d s", *value)
	}
	fmt.Fprintf(dst, "SYNTHETIC %s [%s,%s)\n", scope.repo, scope.from.Format(time.RFC3339), scope.to.Format(time.RFC3339))
	fmt.Fprintf(dst, "timed %d/%d; observed %s; retry %s\n", totals.timed, totals.rows, seconds(totals.observed), seconds(totals.retry))
	fmt.Fprintf(dst, "traversal %s; priced %s; full duration unknown; billing unknown\n", progress, priced)
}

func checkNovemberBytes(t *testing.T, dst *bytes.Buffer, want string) {
	t.Helper()
	if !bytes.Equal(dst.Bytes(), []byte(want)) {
		t.Fatalf("got %q, want %q", dst.Bytes(), want)
	}
}

func TestNovemberDiagnosticBytes(t *testing.T) {
	in, roster, walk, labels := novemberInputs()
	var dst bytes.Buffer
	novemberDiagnostic(&dst, novemberCall, in, novemberStarts(), roster,
		novemberCall, novemberWindow(), "partial", walk, novemberCall, novemberWindow(), labels)
	checkNovemberBytes(t, &dst, wantNovemberBoth)
}

func TestNovemberValidateBeforeDisplay(t *testing.T) {
	for _, name := range []string{"invocation", "repo", "from", "to", "start", "missing start", "duplicate", "negative", "version"} {
		t.Run(name, func(t *testing.T) {
			in, roster, walk, labels := novemberInputs()
			call, starts := novemberCall, novemberStarts()
			switch name {
			case "invocation":
				call = "other"
			case "repo":
				in.scope.repo = "other"
			case "from":
				in.scope.from = in.scope.from.Add(time.Second)
			case "to":
				in.scope.to = in.scope.to.Add(-time.Second)
			case "start":
				in.rows[3].start = in.rows[3].start.Add(time.Second)
			case "missing start":
				starts = starts[1:]
			case "duplicate":
				in.rows[3] = in.rows[2]
			case "negative":
				in.rows[3].seconds = measured(-1)
			case "version":
				in.version++
			}
			var dst bytes.Buffer
			novemberDiagnostic(&dst, call, in, starts, roster,
				novemberCall, novemberWindow(), "partial", walk, novemberCall, novemberWindow(), labels)
			checkNovemberBytes(t, &dst, "")
		})
	}
}

func TestNovemberProofIsolation(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"no traversal", wantNovemberNoTraversal},
		{"no labels", wantNovemberNoLabels},
		{"timing alone", wantNovemberTiming},
		{"stale traversal", wantNovemberNoTraversal},
		{"wrong window", wantNovemberNoTraversal},
		{"duplicate traversal key", wantNovemberNoTraversal},
		{"unsupported traversal", wantNovemberNoTraversal},
		{"stale labels", wantNovemberNoLabels},
		{"wrong repo", wantNovemberNoLabels},
		{"missing label", wantNovemberNoLabels},
		{"duplicate label", wantNovemberNoLabels},
		{"foreign label", wantNovemberNoLabels},
		{"unsupported label", wantNovemberNoLabels},
		{"unverified retry", wantNovemberUnverified},
		{"reclassified retry", wantNovemberUnverified},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, roster, walk, labels := novemberInputs()
			walkCall, labelCall := novemberCall, novemberCall
			walkScope, labelScope := novemberWindow(), novemberWindow()
			state := "partial"
			switch tc.name {
			case "no traversal":
				walk = nil
			case "no labels":
				labels = nil
			case "timing alone":
				walk, labels = nil, nil
			case "stale traversal":
				walkCall = "previous"
			case "wrong window":
				walkScope.to = walkScope.to.Add(time.Second)
			case "duplicate traversal key":
				walk[3] = walk[0]
			case "unsupported traversal":
				state = "complete"
			case "stale labels":
				labelCall = "previous"
			case "wrong repo":
				labelScope.repo = "other"
			case "missing label":
				labels = labels[1:]
			case "duplicate label":
				labels[2] = labels[1]
			case "foreign label":
				labels[0].key.attempt = "third"
			case "unsupported label":
				labels[3].state = "unknown"
			case "unverified retry":
				roster = nil
			case "reclassified retry":
				in.rows[1].class = originalJob
			}
			var dst bytes.Buffer
			novemberDiagnostic(&dst, novemberCall, in, novemberStarts(), roster,
				walkCall, walkScope, state, walk, labelCall, labelScope, labels)
			checkNovemberBytes(t, &dst, tc.want)
		})
	}

	t.Run("separate verified zero", func(t *testing.T) {
		at := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
		in := typedEvidence{evidenceV1, novemberWindow(), time.Second, []observation{
			{membership{executionKey{"r", "fresh", "first", "unit"}, originalJob}, at, measured(7)},
		}}
		starts := []novemberStart{
			{executionKey{"r", "fresh", "first", "unit"}, time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)},
		}
		roster := []membership{{executionKey{"r", "fresh", "first", "unit"}, originalJob}}
		labels := []novemberStatus{{executionKey{"r", "fresh", "first", "unit"}, "unpriced"}}
		for _, want := range []string{wantNovemberZero, wantNovemberNoClass} {
			var dst bytes.Buffer
			novemberDiagnostic(&dst, novemberCall, in, starts, roster,
				"", evidenceScope{}, "", nil, novemberCall, novemberWindow(), labels)
			checkNovemberBytes(t, &dst, want)
			roster = nil
		}
	})
}
