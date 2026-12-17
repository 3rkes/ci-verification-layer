package exactdurationrender

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"
)

func nanos(n int64) *int64 { return &n }

func novemberRoster() map[fixtureID]string {
	return map[fixtureID]string{
		{"r", "old", "first", "build"}:    "Q73",
		{"r", "old", "second", "build"}:   "D19",
		{"r", "old", "first", "missing"}:  "X42",
		{"r", "old", "first", "reversed"}: "K86",
	}
}

func novemberRows() []fixtureRow {
	return []fixtureRow{
		{fixtureID{"r", "old", "first", "missing"}, nil, "first"},
		{fixtureID{"r", "old", "second", "build"}, nanos(2e9), "retry"},
		{fixtureID{"r", "old", "first", "build"}, nanos(61e9), "first"},
		{fixtureID{"r", "old", "first", "reversed"}, nil, "first"},
	}
}

const novemberText = `Fixture-only membership (alias duration_ns retry_class):
X42 unknown first
D19 2000000000 retry
Q73 61000000000 first
K86 unknown first
`

const novemberJSON = `[
	{"alias":"X42","duration_ns":null,"retry_class":"first"},
	{"alias":"D19","duration_ns":"2000000000","retry_class":"retry"},
	{"alias":"Q73","duration_ns":"61000000000","retry_class":"first"},
	{"alias":"K86","duration_ns":null,"retry_class":"first"}
]`

func decodeFixtureValue(s string, dst any) bool {
	// Decode alone would accept a trailing value.
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	return json.Valid([]byte(s)) && dec.Decode(dst) == nil
}

// Compare decoded objects so missing keys, null, numbers and strings differ.
func matchesFixtureJSON(got, reportJSON, membership string) bool {
	var actual, want map[string]any
	var rows []any
	if !decodeFixtureValue(got, &actual) ||
		!decodeFixtureValue(reportJSON, &want) ||
		!decodeFixtureValue(membership, &rows) || want == nil || rows == nil {
		return false
	}
	want["fixture_only_membership"] = rows
	return reflect.DeepEqual(actual, want)
}

func TestFixtureObservedSecondsPrecision(t *testing.T) {
	rows := []fixtureRow{
		{fixtureID{"r", "old", "first", "build"}, nanos(9007199254740992), "first"},
	}
	v, err := renderAliasFixture(rows, map[fixtureID]string{
		{"r", "old", "first", "build"}: "Q73",
	})
	if err != nil {
		t.Fatal(err)
	}
	const reportJSON = `{
		"cohort":"partial","observed_rows":1,"full_cohort_total":null,
		"observed_seconds":9007199.254740992,"full_duration_seconds":null,"actual_billing":null,
		"timed_among_observed_rows":"1/1","priced_among_observed_rows":"0/1"
	}`
	const membership = `[{"alias":"Q73","duration_ns":"9007199254740992","retry_class":"first"}]`
	if !matchesFixtureJSON(v.JSON, reportJSON, membership) {
		t.Fatalf("unexpected exact report: %s", v.JSON)
	}
	// These adjacent nanosecond values round to the same float64.
	changed := strings.Replace(v.JSON, `"observed_seconds":9007199.254740992`,
		`"observed_seconds":9007199.254740993`, 1)
	if changed == v.JSON || !json.Valid([]byte(changed)) {
		t.Fatal("expected a valid one-nanosecond mutation")
	}
	if matchesFixtureJSON(changed, reportJSON, membership) {
		t.Error("accepted a one-nanosecond change to observed_seconds")
	}
	if matchesFixtureJSON(v.JSON+"{}", reportJSON, membership) {
		t.Error("accepted a trailing JSON value")
	}
}

func TestFixtureNovemberViews(t *testing.T) {
	txt := read(t, "snapshots/november.txt")
	js := read(t, "snapshots/november.json")
	got, err := renderAliasFixture(novemberRows(), novemberRoster())
	if err != nil {
		t.Fatal(err)
	}
	want := txt + novemberText
	if got.Text != want {
		t.Errorf("November text: %s", got.Text)
	}
	if !matchesFixtureJSON(got.JSON, js, novemberJSON) {
		t.Errorf("November JSON: %s", got.JSON)
	}
	check(t, november(t), "november", true)

	for name, mutate := range map[string]func(string) string{
		"missing alias": func(s string) string { return strings.Replace(s, "Q73", "", 1) },
		"foreign alias": func(s string) string { return strings.Replace(s, "D19", "H55", 1) },
		"duplicate":     func(s string) string { return strings.Replace(s, "Q73", "D19", 1) },
		"untimed substitution": func(s string) string {
			return strings.Replace(s, "K86", "X42", 1)
		},
		"swap measured labels": strings.NewReplacer("D19", "Q73", "Q73", "D19").Replace,
	} {
		t.Run(name, func(t *testing.T) {
			if mutate(got.Text) == want {
				t.Error("text accepted altered membership")
			}
			altered := mutate(got.JSON)
			if !json.Valid([]byte(altered)) || matchesFixtureJSON(altered, js, novemberJSON) {
				t.Error("expected valid JSON with mismatched evidence")
			}
		})
	}
}

func TestFixtureExactViews(t *testing.T) {
	rows := novemberRows()
	rows[1].ns = nanos(750000000)
	rows[0].ns = nanos(0)
	rows[3].class = "unknown"
	v, err := renderAliasFixture(rows, novemberRoster())
	if err != nil {
		t.Fatal(err)
	}
	const want = `Cohort: partial
Observed rows: 4
Full cohort total: unknown
Observed seconds: 61.75
Full duration (seconds): unknown
Actual billing: unknown
Timed among observed rows: 3/4
Priced among observed rows: 0/4
Fixture-only membership (alias duration_ns retry_class):
X42 0 first
D19 750000000 retry
Q73 61000000000 first
K86 unknown unknown
`
	if v.Text != want {
		t.Errorf("fractional text: %s", v.Text)
	}
	if !matchesFixtureJSON(v.JSON, `{
		"cohort":"partial","observed_rows":4,"full_cohort_total":null,
		"observed_seconds":61.75,"full_duration_seconds":null,"actual_billing":null,
		"timed_among_observed_rows":"3/4","priced_among_observed_rows":"0/4"
	}`, `[
		{"alias":"X42","duration_ns":"0","retry_class":"first"},
		{"alias":"D19","duration_ns":"750000000","retry_class":"retry"},
		{"alias":"Q73","duration_ns":"61000000000","retry_class":"first"},
		{"alias":"K86","duration_ns":null,"retry_class":"unknown"}
	]`) {
		t.Errorf("fractional JSON: %s", v.JSON)
	}
}

func TestFixtureAttribution(t *testing.T) {
	rows := novemberRows()[1:3]
	rows[0].ns, rows[1].ns = nanos(5e9), nanos(7e9)
	rows[0].id = fixtureID{"r", "other", "first", "test"}
	aliases := map[fixtureID]string{
		{"r", "other", "first", "test"}: "D19",
		{"r", "old", "first", "build"}:  "Q73",
	}
	for _, class := range []string{"first", "unknown"} {
		rows[0].class = class
		v, err := renderAliasFixture(rows, aliases)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(v.Text, "Observed seconds: 12\n") ||
			!strings.HasSuffix(v.Text, "D19 5000000000 "+class+"\nQ73 7000000000 first\n") {
			t.Errorf("12s text: %s", v.Text)
		}
		if !matchesFixtureJSON(v.JSON, `{
			"cohort":"partial","observed_rows":2,"full_cohort_total":null,
			"observed_seconds":12,"full_duration_seconds":null,"actual_billing":null,
			"timed_among_observed_rows":"2/2","priced_among_observed_rows":"0/2"
		}`, `[
			{"alias":"D19","duration_ns":"5000000000","retry_class":"`+class+`"},
			{"alias":"Q73","duration_ns":"7000000000","retry_class":"first"}
		]`) {
			t.Errorf("12s JSON: %s", v.JSON)
		}
	}
}

func TestFixtureNanosecond(t *testing.T) {
	rows := novemberRows()
	rows[1].ns = nanos(2000000001)
	v, err := renderAliasFixture(rows, novemberRoster())
	if err != nil {
		t.Fatal(err)
	}
	txt := strings.Replace(read(t, "snapshots/november.txt"), "seconds: 63", "seconds: 63.000000001", 1)
	if v.Text != txt+strings.Replace(novemberText, "2000000000", "2000000001", 1) {
		t.Errorf("lost nanosecond in text: %s", v.Text)
	}
	js := strings.Replace(read(t, "snapshots/november.json"), "63,", "63.000000001,", 1)
	if !matchesFixtureJSON(v.JSON, js, strings.Replace(novemberJSON, "2000000000", "2000000001", 1)) {
		t.Errorf("lost nanosecond in JSON: %s", v.JSON)
	}
}

func TestFixtureRejectRoster(t *testing.T) {
	rows, roster := novemberRows(), novemberRoster()
	id := rows[0].id
	for _, replacement := range []string{"", "X42\n", "old", "K86"} {
		bad := maps.Clone(roster)
		bad[id] = replacement
		if got, err := renderAliasFixture(rows, bad); err == nil || got != (Views{}) {
			t.Errorf("accepted invalid binding %q", replacement)
		}
	}
	delete(roster, id)
	if got, err := renderAliasFixture(rows, roster); err == nil || got != (Views{}) {
		t.Error("accepted missing binding")
	}
	roster[fixtureID{"r", "other", "first", "missing"}] = "X42"
	if got, err := renderAliasFixture(rows, roster); err == nil || got != (Views{}) {
		t.Error("accepted foreign binding")
	}
}
