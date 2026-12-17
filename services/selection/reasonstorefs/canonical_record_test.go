package reasonstorefs

import (
	"crypto/sha256"
	"errors"
	"math"
	"os"
	"strings"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestLookup1368CanonicalUnicodeAndSignedZero(t *testing.T) {
	dir := t.TempDir()
	neg := math.Copysign(0, -1)
	want := fixture(neg)
	if err := openTest(t, dir).Save(decision, ids, want); err != nil {
		t.Fatal(err)
	}
	check(t, openTest(t, dir), want)
}

func TestLookup1368RejectsNoncanonicalBatch(t *testing.T) {
	const graph = `{"rule":"outside_coverage_and_import_graph"}`
	const entry = `"a":` + graph
	for _, tc := range []struct{ name, old, replacement string }{
		{"duplicate decision", `"Decision":"d"`, `"Decision":"d","Decision":"d"`},
		{"duplicate test", entry, entry + "," + entry},
		{"duplicate rule", `"rule":`, `"rule":"model_score","rule":`},
		{"decision alias", `"Decision"`, `"decision"`},
		{"rule alias", `"rule"`, `"Rule"`},
		{"unknown batch field", `"Reasons":`, `"extra":1,"Reasons":`},
		{"unknown reason field", `"rule":`, `"extra":1,"rule":`},
		{"null graph score", graph, `{"rule":"outside_coverage_and_import_graph","score":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTest(t, t.TempDir())
			const id ev.DecisionID = "d"
			tests := []ev.TestID{"a", "sibling"}
			if err := s.Save(id, tests, map[ev.TestID]ev.Reason{"a": {Rule: ev.OutsideGraph}, "sibling": {Rule: ev.OutsideGraph}}); err != nil {
				t.Fatal(err)
			}
			path := s.path(id)
			record, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			original := string(record[sha256.Size:])
			body := strings.Replace(original, tc.old, tc.replacement, 1)
			if body == original {
				t.Fatal("fixture did not change")
			}
			sum := sha256.Sum256([]byte(body))
			if err := os.WriteFile(path, append(sum[:], body...), 0600); err != nil {
				t.Fatal(err)
			}
			for _, test := range tests {
				got, err := s.Lookup(id, test)
				if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
					t.Errorf("Lookup(%q) = %#v, %v; want zero reason and ErrFullSuite", test, got, err)
				}
			}
		})
	}
}
