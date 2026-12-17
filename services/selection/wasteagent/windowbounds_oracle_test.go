package wasteagent_test

import (
	"math/bits"
	"testing"

	wa "github.com/3rkes/ci-verification-layer/services/selection/wasteagent"
)

// Each bit assigns one change to an agent (set) or human (clear).
// Only confirmed observations constrain a population. The trailing
// missing changes have no constraints at all.
func feasibleWindow1231(states string, total int) (int, int) {
	low, high := total, 0
populations:
	for mask := 0; mask < 1<<total; mask++ {
		for i, state := range states {
			agent := mask&(1<<i) != 0
			if (state == 'A' && !agent) || (state == 'H' && agent) {
				continue populations
			}
		}
		count := bits.OnesCount(uint(mask))
		low, high = min(low, count), max(high, count)
	}
	return low, high
}

func TestBoundWindowShareOracle1231(t *testing.T) {
	evidence := map[byte][]string{
		'A': {"agent"}, 'H': {"human"}, '-': nil,
		'U': {"unsupported"}, 'C': {"agent", "human"},
	}
	var visit func(string)
	visit = func(states string) {
		var page wa.RosterPage
		for i := range states {
			id := string("abc"[i])
			page.IDs = append(page.IDs, id)
			for _, record := range evidence[states[i]] {
				page.Deliveries = append(page.Deliveries, wa.Delivery{ChangeID: id, Provenance: record})
			}
		}
		// Split the roster with one shared ID and send evidence across pages.
		mid := len(states) / 2
		split := len(page.Deliveries) / 2
		overlap := []wa.RosterPage{
			{IDs: page.IDs[:min(mid+1, len(states))], Deliveries: page.Deliveries[split:]},
			{IDs: page.IDs[mid:], Deliveries: page.Deliveries[:split]},
		}
		for missing := 0; missing <= 2; missing++ {
			total := len(states) + missing
			low, high := feasibleWindow1231(states, total)
			check := func(layout string, pages []wa.RosterPage) (int, int) {
				t.Helper()
				n := total
				got, err := wa.BoundWindowShare(pages, &n)
				if err != nil || got.Total == nil || *got.Total != total || got.Missing == nil || *got.Missing != missing || got.Lower == nil || got.Upper == nil {
					t.Fatalf("%q %s total=%d: invalid window %+v, %v", states, layout, total, got, err)
				}
				return *got.Lower, *got.Upper
			}
			if total == 0 {
				continue
			}
			for layout, pages := range map[string][]wa.RosterPage{
				"single":  {page},
				"overlap": overlap,
				"repeat":  {page, {Deliveries: page.Deliveries}},
			} {
				l, h := check(layout, pages)
				if l != low || h != high {
					t.Fatalf("%q %s: got [%d,%d]/%d, want [%d,%d]/%d", states, layout, l, h, total, low, high, total)
				}
			}
			for i, state := range states {
				if state != 'A' && state != 'H' {
					continue
				}
				opposite := "human"
				if state == 'H' {
					opposite = "agent"
				}
				extra := wa.Delivery{ChangeID: page.IDs[i], Provenance: opposite}
				l, h := check("contradiction", []wa.RosterPage{page, {Deliveries: []wa.Delivery{extra}}})
				if l > low || h < high {
					t.Fatalf("%q contradiction at %d narrowed [%d,%d]/%d to [%d,%d]/%d", states, i, low, high, total, l, h, total)
				}
			}
		}
		if len(states) < 3 {
			for _, state := range "AH-UC" {
				visit(states + string(state))
			}
		}
	}
	visit("")
}

func TestBoundWindowShareDenominators1231(t *testing.T) {
	zero := 0
	empty, err := wa.BoundWindowShare(nil, &zero)
	if err != nil || empty.Total == nil || *empty.Total != 0 || empty.Missing == nil || *empty.Missing != 0 || empty.Lower != nil || empty.Upper != nil {
		t.Fatalf("zero denominator: %+v, %v", empty, err)
	}
	pages := []wa.RosterPage{{IDs: []string{"a"}, Deliveries: []wa.Delivery{{ChangeID: "a", Provenance: "agent"}}}}
	unknown, err := wa.BoundWindowShare(pages, nil)
	if err != nil || unknown.Observed.Agent != 1 || unknown.Total != nil || unknown.Missing != nil || unknown.Lower != nil || unknown.Upper != nil {
		t.Fatalf("unavailable independent total: %+v, %v", unknown, err)
	}
}
