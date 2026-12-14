package wastetimeoutput

import "testing"

// Each delta is one scripted movement in integer milliseconds. Inspect every
// movement, even within a single phase, so a recovery cannot hide a reversal.
type clock struct {
	elapsed int
}

func (c *clock) advance(deltas []int) string {
	for _, delta := range deltas {
		if delta < 0 {
			return "failed: clock reversed"
		}
		if delta >= 900000-c.elapsed {
			return "incomplete: deadline"
		}
		c.elapsed += delta
	}
	return ""
}

type flush struct {
	format string
	ticks  []int
	fails  bool
}

type result struct {
	status string
	marker string
}

func invoke(acquire, prepare []int, flushes []flush) result {
	var c clock // Invocation is elapsed millisecond zero.
	for _, phase := range [][]int{acquire, prepare} {
		if reason := c.advance(phase); reason != "" {
			return result{status: reason}
		}
	}
	durable := map[string]bool{}
	for _, f := range flushes {
		if reason := c.advance(f.ticks); reason != "" {
			return result{status: reason}
		}
		if f.fails {
			return result{status: "failed: sync"}
		}
		durable[f.format] = true // Fake durable acknowledgement after the flush.
	}
	if !durable["text"] || !durable["json"] {
		return result{status: "incomplete: format pair"}
	}
	return result{status: "complete", marker: "success"}
}

func TestInvocationDeadline(t *testing.T) {
	check := func(t *testing.T, want result, acquire, prepare []int, writes ...flush) {
		t.Helper()
		if got := invoke(acquire, prepare, writes); got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
	text := flush{format: "text", ticks: []int{300000}}
	json := flush{format: "json", ticks: []int{299999}}
	prep := []int{300000}
	deadline := result{status: "incomplete: deadline"}
	reversed := result{status: "failed: clock reversed"}
	missing := result{status: "incomplete: format pair"}
	failed := result{status: "failed: sync"}

	t.Run("899999msAfterBothFlushes", func(t *testing.T) {
		check(t, result{status: "complete", marker: "success"}, nil, prep, text, json)
	})
	t.Run("900000msDuringFinalSync", func(t *testing.T) {
		last := flush{format: "json", ticks: []int{299999, 1}}
		check(t, deadline, nil, prep, text, last)
	})
	t.Run("DeadlineDuringPreparation", func(t *testing.T) {
		check(t, deadline, nil, []int{900000}, text, json)
	})
	t.Run("DeadlineDuringFirstFlush", func(t *testing.T) {
		check(t, deadline, nil, []int{600000}, text, json)
	})
	t.Run("AcquisitionCountsFromInvocation", func(t *testing.T) {
		check(t, deadline, []int{1}, prep, text, json)
	})
	t.Run("ReversalAtCheckpoint", func(t *testing.T) {
		check(t, reversed, []int{10}, []int{-1}, text, json)
	})
	t.Run("ReversalRecoversBeforeFinalCheckpoint", func(t *testing.T) {
		last := flush{format: "json", ticks: []int{10, -1, 2}}
		check(t, reversed, nil, nil, text, last)
	})
	t.Run("TextSyncFails", func(t *testing.T) {
		bad := text
		bad.fails = true
		check(t, failed, nil, nil, bad, json)
	})
	t.Run("JSONSyncFails", func(t *testing.T) {
		bad := json
		bad.fails = true
		check(t, failed, nil, nil, text, bad)
	})
	t.Run("MissingText", func(t *testing.T) {
		check(t, missing, nil, nil, json)
	})
	t.Run("DuplicateTextMissingJSON", func(t *testing.T) {
		check(t, missing, nil, nil, text, text)
	})
}
