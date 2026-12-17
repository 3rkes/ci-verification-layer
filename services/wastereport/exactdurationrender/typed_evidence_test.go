package exactdurationrender

import (
	"math"
	"testing"
	"time"
)

func measured(s int64) *int64 { return &s }

func partialNovember() (typedEvidence, evidenceScope, []membership) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	in := typedEvidence{evidenceV1, evidenceScope{"r", start, end}, time.Second, []observation{
		{membership{executionKey{"r", "old", "first", "build"}, originalJob}, start, measured(61)},
		{membership{executionKey{"r", "old", "second", "build"}, retriedJob}, end.Add(-time.Second), measured(2)},
		{membership{executionKey{"r", "old", "first", "missing"}, originalJob}, start, nil},
		{membership{executionKey{"r", "old", "first", "reversed"}, originalJob}, start, nil},
	}}
	return in, evidenceScope{"r", start, end}, []membership{
		{executionKey{"r", "old", "first", "missing"}, originalJob},
		{executionKey{"r", "old", "first", "reversed"}, originalJob},
		{executionKey{"r", "old", "second", "build"}, retriedJob},
		{executionKey{"r", "old", "first", "build"}, originalJob},
	}
}

func TestMatchedScopeVerifiedZero(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	in := typedEvidence{evidenceV1, evidenceScope{"sample", start, end}, time.Second, []observation{
		{membership{executionKey{"sample", "a", "1", "unit"}, originalJob}, start, measured(8)},
	}}
	proof := []membership{{executionKey{"sample", "a", "1", "unit"}, originalJob}}
	got, err := assessEvidence(in, evidenceScope{"sample", start, end}, proof)
	if err != nil || got.observed == nil || *got.observed != 8 || got.retry == nil || *got.retry != 0 {
		t.Fatalf("expected eight observed and verified zero retries, got %+v, %v", got, err)
	}
}

func checkNovember(t *testing.T, in typedEvidence, scope evidenceScope, proof []membership, known bool) {
	t.Helper()
	got, err := assessEvidence(in, scope, proof)
	if err != nil || got.rows != 4 || got.timed != 2 || got.observed == nil || *got.observed != 63 {
		t.Fatalf("expected 63 seconds, 2/4 timed, got %+v, %v", got, err)
	}
	if (got.retry != nil) != known || (got.retry != nil && *got.retry != 2) {
		t.Fatalf("retry seconds = %s, expected two seconds known=%t", display(got.retry), known)
	}
}

func TestReclassifiedTwoSecondRetryKeeps63Observed(t *testing.T) {
	in, scope, proof := partialNovember()
	checkNovember(t, in, scope, proof, true)
	in.rows[1].class = originalJob
	checkNovember(t, in, scope, proof, false)
}

func TestMissingRetryEvidenceKeepsObservedDuration(t *testing.T) {
	in, scope, proof := partialNovember()
	checkNovember(t, in, scope, nil, false)
	checkNovember(t, in, scope, proof[1:], false)
	checkNovember(t, in, scope, append(proof, proof[0]), false)
	in.rows[1].class = 0
	checkNovember(t, in, scope, proof, false)
}

func TestSameCountProofSubstitution(t *testing.T) {
	for _, key := range []executionKey{
		{"other", "old", "first", "missing"},
		{"r", "new", "first", "missing"},
		{"r", "old", "second", "missing"},
		{"r", "old", "first", "extra"},
		{"r", "old", "first", "reversed"},
	} {
		in, scope, proof := partialNovember()
		proof[0].key = key
		checkNovember(t, in, scope, proof, false)
	}
}

func TestUntimedRetryWithholdsSubtotal(t *testing.T) {
	in, scope, proof := partialNovember()
	in.rows[1].seconds = nil
	got, err := assessEvidence(in, scope, proof)
	if err != nil || got.retry != nil || got.observed == nil || *got.observed != 61 {
		t.Fatalf("expected unknown retry and 61 observed, got %+v, %v", got, err)
	}
}

func rejectEvidence(t *testing.T, mutate func(*typedEvidence)) {
	t.Helper()
	in, scope, proof := partialNovember()
	mutate(&in)
	if got, err := assessEvidence(in, scope, proof); err == nil || got != (evidenceTotals{}) {
		t.Fatalf("expected rejection, got %+v, %v", got, err)
	}
}

func TestWrongRepoOrWindow(t *testing.T) {
	rejectEvidence(t, func(in *typedEvidence) { in.scope.repo = "R" })
	rejectEvidence(t, func(in *typedEvidence) { in.rows[0].key.repo = "other" })
	rejectEvidence(t, func(in *typedEvidence) { in.scope.to = in.scope.to.Add(time.Second) })
	rejectEvidence(t, func(in *typedEvidence) { in.scope.from = in.scope.from.Add(-time.Second) })
	rejectEvidence(t, func(in *typedEvidence) { in.rows[2].key = in.rows[3].key })
}

func TestHalfOpenUTCWitnesses(t *testing.T) {
	in, scope, proof := partialNovember()
	in.rows[2].start = scope.from
	checkNovember(t, in, scope, proof, true)
	rejectEvidence(t, func(in *typedEvidence) { in.rows[2].start = in.scope.to })
	rejectEvidence(t, func(in *typedEvidence) { in.rows[2].start = in.scope.from.Add(-time.Second) })
	for _, end := range []time.Time{scope.from, scope.from.Add(-time.Second), scope.to.In(time.FixedZone("other", 0))} {
		in.scope.to = end
		if _, err := assessEvidence(in, in.scope, proof); err == nil {
			t.Fatal("accepted invalid bounds", end)
		}
	}
}

func TestUnknownEvidenceVersion(t *testing.T) {
	rejectEvidence(t, func(in *typedEvidence) { in.version++ })
}

func TestSourcePrecisionMismatch(t *testing.T) {
	rejectEvidence(t, func(in *typedEvidence) { in.resolution = time.Millisecond })
	rejectEvidence(t, func(in *typedEvidence) { in.rows[1].start = in.rows[1].start.Add(time.Nanosecond) })
}

func TestCheckedArithmeticOverflow(t *testing.T) {
	rejectEvidence(t, func(in *typedEvidence) { in.rows[0].seconds = measured(-1) })
	rejectEvidence(t, func(in *typedEvidence) { in.rows[0].seconds = measured(math.MaxInt64 - 1) })
	in, scope, proof := partialNovember()
	in.rows[0].seconds = measured(math.MaxInt64 - 2)
	got, err := assessEvidence(in, scope, proof)
	if err != nil || got.observed == nil || *got.observed != math.MaxInt64 {
		t.Fatalf("expected exact maximum, got %+v, %v", got, err)
	}
}
