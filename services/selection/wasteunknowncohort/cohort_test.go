package wasteunknowncohort

import "testing"

type observation struct {
	id, scope string
	verified  bool
	seconds   int
}

var cohort = map[string]bool{"unit": true, "integration": true}

var roster = []observation{
	{"control", "unit", true, 11},
	{"missing", "", false, 7},
	{"unproved", "nightly", false, 13},
	{"nonmember", "nightly", true, 17},
}

func membership(row observation) string {
	if row.scope == "" || !row.verified {
		return "unknown"
	}
	if cohort[row.scope] {
		return "member"
	}
	return "nonmember"
}

func TestScopeEvidence(t *testing.T) {
	want := map[string]string{"control": "member", "missing": "unknown", "unproved": "unknown", "nonmember": "nonmember"}
	for _, row := range roster {
		t.Run(row.id, func(t *testing.T) {
			if got := membership(row); got != want[row.id] {
				t.Errorf("membership = %q, want %q", got, want[row.id])
			}
		})
	}
}

type work struct{ rows, seconds int }

func (w *work) add(row observation) {
	w.rows++
	w.seconds += row.seconds
}

func TestMeasuredWork(t *testing.T) {
	var observed, retained, excluded, unknown, member work
	for _, row := range roster {
		observed.add(row)
		switch membership(row) {
		case "nonmember":
			excluded.add(row)
		case "unknown":
			unknown.add(row)
			retained.add(row)
		case "member":
			member.add(row)
			retained.add(row)
		}
	}
	for _, check := range []struct {
		name      string
		got, want work
	}{
		{"observed", observed, work{4, 48}},
		{"retained", retained, work{3, 31}},
		{"excluded", excluded, work{1, 17}},
		{"unknown", unknown, work{2, 20}},
		{"member", member, work{1, 11}},
	} {
		if check.got != check.want {
			t.Errorf("%s work = %+v, want %+v", check.name, check.got, check.want)
		}
	}
}
