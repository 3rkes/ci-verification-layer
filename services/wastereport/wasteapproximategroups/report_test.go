package wasteapproximategroups

import (
	"fmt"
	"strings"
	"testing"
)

// Membership comes from the fixture roster independently of its observations.
func fixtureReport(groups []string, minutes map[string]int) string {
	var report strings.Builder
	fmt.Fprintf(&report, "Group membership: %d\n", len(groups))
	subtotal, observed := 0, 0
	for _, group := range groups {
		value, ok := minutes[group]
		if !ok {
			fmt.Fprintf(&report, "%s: unavailable\n", group)
			continue
		}
		fmt.Fprintf(&report, "%s: %d min\n", group, value)
		subtotal += value
		observed++
	}
	fmt.Fprintf(&report, "Known subtotal (%d of %d groups): %d min\n", observed, len(groups), subtotal)
	if observed == len(groups) {
		fmt.Fprintf(&report, "Full total: %d min\n", subtotal)
	} else {
		report.WriteString("Full total: unknown\n")
	}
	return report.String()
}

func TestCompleteObservedGroups(t *testing.T) {
	got := fixtureReport([]string{"Alder", "Birch"}, map[string]int{"Alder": 17, "Birch": 0})
	const want = `Group membership: 2
Alder: 17 min
Birch: 0 min
Known subtotal (2 of 2 groups): 17 min
Full total: 17 min
`
	if got != want {
		t.Fatalf("report:\n%s\nwant:\n%s", got, want)
	}
}

func TestUnavailableGroupWithMeasuredZero(t *testing.T) {
	got := fixtureReport([]string{"Alder", "Birch", "Cedar"}, map[string]int{"Alder": 17, "Birch": 0})
	const want = `Group membership: 3
Alder: 17 min
Birch: 0 min
Cedar: unavailable
Known subtotal (2 of 3 groups): 17 min
Full total: unknown
`
	if got != want {
		t.Fatalf("report:\n%s\nwant:\n%s", got, want)
	}
}
