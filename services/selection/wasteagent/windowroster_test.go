package wasteagent

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestWindowRoster1230Overlap(t *testing.T) {
	const a, b, c, d = "private-A", "private-B", "private-C", "private-D"
	expected := []string{c, b, a}
	pages := []RosterPage{
		{[]string{d, a}, []Delivery{{b, "human"}, {c, "agent"}, {d, "agent"}}},
		{[]string{a, b, d}, []Delivery{{a, "agent"}, {a, "agent"}}},
	}
	snapshot := func() string {
		data, err := json.Marshal([]any{expected, pages})
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	before := snapshot()
	observed, err := CountRosterPagesDetailed(pages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReconcileWindowRoster(pages, expected)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Observed, observed) || got.Observed.Agent != 2 ||
		got.Observed.Unmatched != 1 || got.Observed.ExcessAppearances != 2 {
		t.Fatalf("observed evidence changed: %+v", got.Observed)
	}
	if *got.Total != 3 || *got.Missing != 1 || *got.Unexpected != 1 ||
		*got.Lower != 1 || *got.Upper != 2 {
		t.Fatalf("incorrect window: %s", windowRoster1230JSON(t, got))
	}
	if snapshot() != before {
		t.Fatal("inputs changed")
	}
	if strings.Contains(windowRoster1230JSON(t, got), "private-") {
		t.Fatal("identifier leaked")
	}
}

func windowRoster1230JSON(t *testing.T, got WindowRoster) string {
	t.Helper()
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWindowRoster1230Scope(t *testing.T) {
	pages := []RosterPage{{[]string{"a"}, []Delivery{{"a", "human"}, {"a", "agent"}}}}
	unknown, err := ReconcileWindowRoster(pages, nil)
	if err != nil || unknown.Total != nil || unknown.Missing != nil || unknown.Unexpected != nil ||
		unknown.Lower != nil || unknown.Upper != nil || unknown.Observed.Unknown != 1 {
		t.Fatalf("nil: %+v %v", unknown, err)
	}
	empty, err := ReconcileWindowRoster(pages, []string{})
	if err != nil || *empty.Total != 0 || *empty.Missing != 0 || *empty.Unexpected != 1 ||
		empty.Lower != nil || empty.Upper != nil || !reflect.DeepEqual(empty.Observed, unknown.Observed) {
		t.Fatalf("empty: %+v %v", empty, err)
	}
	exact, err := ReconcileWindowRoster(pages, []string{"a", "A", " a"})
	if err != nil || *exact.Missing != 2 || *exact.Unexpected != 0 || *exact.Lower != 0 || *exact.Upper != 3 {
		t.Fatalf("exact: %+v %v", exact, err)
	}
	absent, err := ReconcileWindowRoster(nil, []string{"a"})
	if err != nil || *absent.Missing != 1 || *absent.Unexpected != 0 || *absent.Lower != 0 || *absent.Upper != 1 {
		t.Fatalf("absent: %+v %v", absent, err)
	}
}

func TestWindowRoster1230Invalid(t *testing.T) {
	for _, ids := range [][]string{{"private-ID", " "}, {"private-ID", "private-ID"}} {
		valid := []RosterPage{{IDs: []string{"ok"}}}
		for _, tc := range []struct {
			pages    []RosterPage
			expected []string
		}{
			{valid, ids}, {append(valid, RosterPage{IDs: ids}), nil},
		} {
			got, err := ReconcileWindowRoster(tc.pages, tc.expected)
			if err == nil || strings.Contains(err.Error(), "private-ID") || got != (WindowRoster{}) {
				t.Fatalf("invalid scope: %+v %v", got, err)
			}
		}
	}
}
