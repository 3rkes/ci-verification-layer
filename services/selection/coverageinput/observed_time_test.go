package coverageinput

import (
	"slices"
	"testing"
)

func TestObservedTimeWireGrammar(t *testing.T) {
	const id = "example/p.TestClock"
	run := fixture("go", id)
	measured := func(stamp string, attempt int, path string) []byte {
		e := delivery(run, id, path)
		e["observed_at"] = stamp
		e["test_attempt"] = attempt
		return wire(t, e)
	}
	hasValidPath := func(got Evidence) bool {
		return len(got.Tests) == 1 && got.Tests[0].ID == id &&
			slices.Equal(got.Tests[0].Coverage, []string{"clock.go"})
	}
	const whole = "2026-12-01T01:02:03Z"
	for _, stamp := range []string{whole, "2026-12-01T01:02:03.5Z", "2026-12-01T01:02:03.123456789Z"} {
		got := Normalize(run, [][]byte{measured(stamp, 1, "clock.go")})
		if !got.Usable || len(got.Reasons) != 0 || !hasValidPath(got) {
			t.Errorf("%s: %+v", stamp, got)
		}
	}

	valid := measured(whole, 1, "clock.go")
	for _, stamp := range []string{
		"2026-12-01T1:02:03Z",
		"2026-12-01T01:02:03,5Z",
		"2026-02-30T01:02:03Z",
		"2026-12-01T01:02:03+00:00",
	} {
		t.Run(stamp, func(t *testing.T) {
			bad := measured(stamp, 2, "other.go")
			alone := Normalize(run, [][]byte{bad})
			if alone.Usable || !slices.Equal(alone.Reasons, []string{"invalid_event", "missing_test"}) {
				t.Errorf("alone: %+v", alone)
			}
			for i, pair := range [][][]byte{{bad, valid}, {valid, bad}} {
				got := Normalize(run, pair)
				if got.Usable || !slices.Equal(got.Reasons, []string{"invalid_event"}) || !hasValidPath(got) {
					t.Errorf("order %d: %+v", i, got)
				}
			}
		})
	}

	// Equal instants with distinct wire timestamps are conflicting deliveries.
	other := measured("2026-12-01T01:02:03.0Z", 1, "clock.go")
	if got := Normalize(run, [][]byte{valid, other}); got.Usable || !slices.Equal(got.Reasons, []string{"conflicting_duplicate"}) {
		t.Errorf("timestamp identity lost: %+v", got)
	}
}
