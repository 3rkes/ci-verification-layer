package coverageinput

import (
	"bytes"
	"reflect"
	"slices"
	"testing"
)

func TestWireIdentity1384RejectsMalformedRows(t *testing.T) {
	// Include the replacement rune in discovery so lossy decoding would
	// attribute real coverage to a known test instead of producing an orphan.
	for _, tc := range []struct{ name, id, field, replacement string }{
		{"duplicate test", "case", `"test_id":"case"`, `"test_id":"sibling","test_id":"case"`},
		{"decoded test duplicate", "case", `"test_id":"case"`, `"test_id":"case","test\u005fid":"case"`},
		{"decoded run duplicate", "case", `"run_id":"full"`, `"run_id":"other","r\u0075n_id":"full"`},
		{"decoded attempt duplicate", "case", `"test_attempt":1`, `"test_attempt":2,"test_\u0061ttempt":1`},
		{"test alias", "case", `"test_id"`, `"Test_ID"`},
		{"run attempt alias", "case", `"run_attempt_id"`, `"RUN_ATTEMPT_ID"`},
		{"unpaired high", "case�", `"test_id":"case�"`, `"test_id":"case\uD800"`},
		{"unpaired low", "case�", `"test_id":"case�"`, `"test_id":"case\udfff"`},
		{"invalid pair", "case�A", `"test_id":"case�A"`, `"test_id":"case\uD800\u0041"`},
		{"invalid UTF-8", "case�", `"case�"`, "\"case\xff\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := fixture("go", tc.id, "sibling")
			raw := wire(t, delivery(run, tc.id, "case.go"))
			sibling := wire(t, delivery(run, "sibling", "other.go"))
			bad := bytes.Replace(raw, []byte(tc.field), []byte(tc.replacement), 1)
			if bytes.Equal(raw, bad) {
				t.Fatal("fixture field missing")
			}
			got := Normalize(run, [][]byte{bad, sibling})
			want := []Test{{ID: tc.id}, {ID: "sibling", Coverage: []string{"other.go"}}}
			if got.Usable || !slices.Equal(got.Reasons, []string{"invalid_event", "missing_test"}) || !reflect.DeepEqual(got.Tests, want) {
				t.Fatalf("expected rejected row and intact sibling, got %#v", got)
			}
		})
	}
}

func TestWireIdentity1384PreservesValidEscapes(t *testing.T) {
	for _, tc := range []struct{ name, encoded, id string }{
		{"surrogate pair", `"case\uD83D\ude80"`, "case🚀"},
		{"literal escape", `"case\\uD800"`, `case\uD800`},
		{"escaped quote", `"case\"quoted\""`, `case"quoted"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := fixture("go", tc.id)
			raw := wire(t, delivery(run, "placeholder", "case.go"))
			row := bytes.Replace(raw, []byte(`"placeholder"`), []byte(tc.encoded), 1)
			got := Normalize(run, [][]byte{row})
			want := []Test{{ID: tc.id, Coverage: []string{"case.go"}}}
			if !got.Usable || len(got.Reasons) != 0 || !reflect.DeepEqual(got.Tests, want) {
				t.Fatalf("expected exact measured identity %q, got %#v", tc.id, got)
			}
		})
	}
}
