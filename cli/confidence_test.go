package main

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestSelectionConfidenceBoundaries(t *testing.T) {
	full := decision{Full: true}
	narrow := decision{Tests: []string{"a"}, Reasons: map[string]string{"b": "unchanged"}}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		name, minimum, score string
		want                 decision
	}{
		{"below", "0.9", "0.89", full},
		{"rounds up to minimum", "0.9", "0.89999999999999999", full},
		{"minimum rounds down", "0.90000000000000001", "0.9", full},
		{"negative", "0.9", "-0.1", full},
		{"above one", "0.9", "1.1", full},
		{"rounds down to one", "0.9", "1.00000000000000001", full},
		{"unsupported above minimum", "0.9", "0.95000000000000000001", full},
		{"extreme exponent", "0.9", "1e999999999", full},
		{"quoted", "0.9", `"0.9"`, full},
		{"equal", "0.9", "0.9", narrow},
		{"equivalent decimal", ".90", "90e-2", narrow},
		{"upper bound", "1", "1.0", narrow},
		{"normal", "0.9", "0.95", narrow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"-api", "https://selection.invalid", "-repo", "org/repo",
				"-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40),
				"-runner", "pytest", "-min-confidence", tc.minimum}
			body := `{"tests":["a"],"full_suite":false,"skip_reasons":{"b":"unchanged"},"confidence":` + tc.score + "}"
			http.DefaultTransport = &boundaryTransport{body: strings.NewReader(body)}
			if got := choose(args, strings.NewReader("src/a.py\x00")); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
