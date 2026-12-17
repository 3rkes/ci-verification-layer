package projectionrostercheck

import (
	"testing"
	"time"
)

func TestCheckScoped(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 123, time.UTC)
	end := start.Add(30 * 24 * time.Hour)
	request := Scope{"fixture", "capture-1", start, end}
	build, test := job("build", 1), job("test", 1)
	seconds := int64(17)
	roster := []Identity{build, test}
	rows := []Delivery{{build, &seconds}, {test, nil}}

	for _, tc := range []struct {
		name   string
		scope  Scope
		pinned []Identity
		rows   []Delivery
		reason Reason
	}{
		{"empty", request, nil, nil, Complete},
		{"exact 30 days", request, roster, rows, Complete},
		{"longer", Scope{"fixture", "capture-1", start, end.Add(time.Hour)}, roster, rows, Complete},
		{"missing job", request, roster, rows[:1], RosterMismatch},
		{"unexpected job", request, nil, rows, RosterMismatch},
		{"conflict", request, roster, append(rows, Delivery{build, nil}), ConflictingTime},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckScoped(tc.scope, tc.scope, tc.pinned, tc.rows)
			want := Check(tc.pinned, tc.rows)
			if err != nil || got != want || got.Reason != tc.reason {
				t.Fatalf("got %+v, %v, want %+v with reason %s", got, err, want, tc.reason)
			}
		})
	}

	reject := func(t *testing.T, trusted, supplied Scope, pinned []Identity, delivered []Delivery) {
		t.Helper()
		got, err := CheckScoped(trusted, supplied, pinned, delivered)
		if err != ErrScope || got != (Summary{}) {
			t.Fatalf("got %+v, %v, want zero summary and ErrScope", got, err)
		}
	}

	for name, invalid := range map[string]Scope{
		"blank repo":       {" \t", "capture-1", start, end},
		"blank invocation": {"fixture", " ", start, end},
		"zero length":      {"fixture", "capture-1", start, start},
		"backwards":        {"fixture", "capture-1", end, start},
		"short":            {"fixture", "capture-1", start, end.Add(-time.Nanosecond)},
		"missing start":    {"fixture", "capture-1", time.Time{}, end},
		"non UTC":          {"fixture", "capture-1", start.In(time.FixedZone("east", 3600)), end},
	} {
		t.Run(name, func(t *testing.T) {
			reject(t, invalid, invalid, nil, nil)
			reject(t, invalid, invalid, roster, rows)
		})
	}

	for name, supplied := range map[string]Scope{
		"stale invocation":  {"fixture", "capture-0", start, end},
		"opaque repo":       {"fixture ", "capture-1", start, end},
		"opaque invocation": {"fixture", "capture-1 ", start, end},
		"shift":             {"fixture", "capture-1", start.Add(time.Nanosecond), end.Add(time.Nanosecond)},
		"start only":        {"fixture", "capture-1", start.Add(-time.Nanosecond), end},
		"end only":          {"fixture", "capture-1", start, end.Add(time.Nanosecond)},
	} {
		t.Run(name, func(t *testing.T) {
			reject(t, request, supplied, nil, nil)
			reject(t, request, supplied, roster, rows)
			reject(t, request, supplied, roster, rows[:1])
		})
	}

	t.Run("same total foreign repo", func(t *testing.T) {
		foreign := request
		foreign.Repo = "other"
		otherBuild, otherTest := build, test
		otherBuild.Repo, otherTest.Repo = foreign.Repo, foreign.Repo
		otherRoster := []Identity{otherBuild, otherTest}
		otherRows := []Delivery{{otherBuild, &seconds}, {otherTest, nil}}
		if Check(otherRoster, otherRows) != Check(roster, rows) {
			t.Fatal("fixture must preserve the entire unscoped summary")
		}
		reject(t, request, foreign, otherRoster, otherRows)
		reject(t, request, request, otherRoster, otherRows)
		reject(t, request, request, []Identity{build, otherTest}, rows)
		reject(t, request, request, roster, []Delivery{rows[0], otherRows[1]})
		reject(t, request, request, nil, otherRows)
	})
}

func TestScopedRosterDuplicateProof(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	scope := Scope{"fixture", "capture", start, start.Add(30 * 24 * time.Hour)}
	first, retry := job("build", 1), job("build", 2)
	missing, reversed := job("missing", 1), job("reversed", 1)
	roster := []Identity{first, retry, missing, reversed}
	a, b := int64(61), int64(2)
	rows := []Delivery{{first, &a}, {first, &a}, {retry, &b}, {missing, nil}, {reversed, nil}}

	for _, tc := range []struct {
		name   string
		pinned []Identity
	}{
		{"timed adjacent", []Identity{first, first, retry, missing, reversed}},
		{"timed separated", []Identity{first, retry, missing, reversed, retry}},
		{"untimed adjacent", []Identity{first, retry, missing, missing, reversed}},
		{"untimed separated", []Identity{reversed, first, retry, missing, reversed}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckScoped(scope, scope, tc.pinned, rows)
			if err != ErrScope || got != (Summary{}) {
				t.Fatalf("got %+v, %v, want zero summary and ErrScope", got, err)
			}
		})
	}

	want := Summary{Reason: Complete, Expected: 4, Observed: 4, Timed: 2, MeasuredSeconds: 63}
	if got, err := CheckScoped(scope, scope, roster, rows); err != nil || got != want {
		t.Errorf("retry and replay: got %+v, %v, want %+v, nil", got, err, want)
	}
	if got, err := CheckScoped(scope, scope, nil, nil); err != nil || got != (Summary{Reason: Complete}) {
		t.Errorf("empty: got %+v, %v, want complete empty summary, nil", got, err)
	}
}

func TestCheckScopedIdentityComponents(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	scope := Scope{"fixture", "capture", start, start.Add(30 * 24 * time.Hour)}
	build, test := job("build", 1), job("test", 1)
	seconds := int64(17)
	first := Delivery{build, &seconds}

	for name, invalid := range map[string]Identity{
		"missing revision": {"fixture", "", "run", "test", 1},
		"blank revision":   {"fixture", " \t", "run", "test", 1},
		"missing run":      {"fixture", "revision", "", "test", 1},
		"blank run":        {"fixture", "revision", "\n ", "test", 1},
		"missing job":      job("", 1),
		"blank job":        job("\u2003", 1),
		"zero attempt":     job("test", 0),
		"negative attempt": job("test", -1),
	} {
		for _, tc := range []struct {
			name   string
			roster []Identity
			rows   []Delivery
		}{
			{"roster", []Identity{build, invalid}, []Delivery{first, {test, &seconds}}},
			{"delivery", []Identity{build, test}, []Delivery{first, {invalid, &seconds}}},
			{"both", []Identity{build, invalid}, []Delivery{first, {invalid, &seconds}}},
			{"untimed extra", []Identity{build}, []Delivery{first, {invalid, nil}}},
		} {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				got, err := CheckScoped(scope, scope, tc.roster, tc.rows)
				if err != ErrScope || got != (Summary{}) {
					t.Fatalf("got %+v, %v, want zero summary and ErrScope", got, err)
				}
			})
		}
	}

	retry := job("build", 2)
	for _, tc := range []struct {
		name   string
		roster []Identity
		rows   []Delivery
		want   Summary
	}{
		{"empty", nil, nil, Summary{Reason: Complete}},
		{"retry and redelivery", []Identity{build, retry}, []Delivery{first, first, {retry, &seconds}},
			Summary{Reason: Complete, Expected: 2, Observed: 2, Timed: 2, MeasuredSeconds: 34}},
		{"opaque mismatch", []Identity{build}, []Delivery{{job("build ", 1), nil}},
			Summary{Reason: RosterMismatch, Expected: 1, Observed: 1, Missing: 1, Extra: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckScoped(scope, scope, tc.roster, tc.rows)
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v, want %+v, nil", got, err, tc.want)
			}
		})
	}
}
