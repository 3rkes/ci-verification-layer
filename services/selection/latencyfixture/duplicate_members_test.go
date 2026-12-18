package latencyfixture

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDuplicateResponseMembers(t *testing.T) {
	f := newFixture(t, 2)
	golden, err := json.Marshal(f.expected)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, original, replacement string
	}{
		{"top level", `"full_suite":false`, `"full_suite":true,"full_suite":false`},
		{"nested identical", `"kind":"pytest_nodeid"`, `"kind":"pytest_nodeid","kind":"pytest_nodeid"`},
		{"decoded equivalent", `"test_id":`, `"test\u005fid":"other","test_id":`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.Replace(string(golden), tc.original, tc.replacement, 1)
			if body == string(golden) || !json.Valid([]byte(body)) {
				t.Fatal("expected a changed, syntactically valid response")
			}
			calls := 0
			send := func(req *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
				}
				return localExchange(req)
			}
			got := f.run(send, func() time.Time { return time.Time{} })
			want := report{Requested: 20, Completed: 19, Invalid: 1}
			if got != want || got.passes() {
				t.Fatalf("got %+v (pass %t), want %+v (pass false)", got, got.passes(), want)
			}
		})
	}
}

func TestDistinctResponseObjects(t *testing.T) {
	// Each selected test has its own kind and test_id members.
	got := newFixture(t, 2).run(localExchange, func() time.Time { return time.Time{} })
	want := report{Requested: 20, Completed: 20}
	if got != want || !got.passes() {
		t.Fatalf("got %+v (pass %t), want %+v (pass true)", got, got.passes(), want)
	}
}
