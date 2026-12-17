package snapshotbind

import (
	"context"
	"crypto/sha256"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

func TestResolveEnvelope1371(t *testing.T) {
	clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	req := httpapi.Request{Binding: httpapi.Binding{Version: "selection.v1", Repo: "team/toy", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40), Runner: "go", InventoryID: "suite"}, Inventory: []string{"covered", "empty"}}
	const valid = `{
"Rows":[{"Paths":["toy.go"],"TestID":"covered"},{"Paths":[],"TestID":"empty"}],
"Attempt":2,"Run":"full-11","Measured":"2026-01-02T03:04:05Z",
"inventory_id":"suite","runner":"go","repo":"team/toy","version":"selection.v1",
"head_sha":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
"base_sha":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`
	for _, tc := range []struct{ name, from, to string }{
		{"reordered-measured-empty", "", ""},
		{"duplicate-attempt", `"Attempt":2`, `"Attempt":1,"Attempt":2`},
		{"duplicate-identity", `"repo":`, `"repo":"other/toy","repo":`},
		{"escaped-duplicate", `"Run":`, `"R\u0075n":"full-11","Run":`},
		{"attempt-alias", `"Attempt"`, `"attempt"`},
		{"binding-alias", `"head_sha"`, `"Head_SHA"`},
		{"unexpected", `"Run":`, `"extra":{},"Run":`},
		{"duplicate-row-id", `"TestID":"empty"`, `"TestID":"covered","TestID":"empty"`},
		{"row-alias", `"Paths":[]`, `"paths":[]`},
		{"nested-extra", `"Paths":[]`, `"Paths":[],"extra":{"Paths":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(strings.Replace(valid, tc.from, tc.to, 1))
			reg := Registration{Binding: req.Binding, Inventory: []string{"empty", "covered"}, Run: "full-11", Attempt: 2, Measured: clock, Digest: sha256.Sum256(raw)}
			reads := 0
			got := Resolve(context.Background(), req, []Registration{reg}, func(context.Context, Registration) ([]byte, error) { reads++; return raw, nil }, func() time.Time { return clock }, time.Hour)
			if reads != 1 {
				t.Fatalf("reads = %d, want 1", reads)
			}
			if tc.from == "" {
				want := []Row{{"covered", []string{"toy.go"}}, {"empty", []string{}}}
				if got.Fallback != nil || !reflect.DeepEqual(got.Rows, want) {
					t.Fatalf("unexpected result: %+v", got)
				}
				return
			}
			d := got.Fallback
			if got.Rows != nil || d == nil || !d.FullSuite || d.Binding != req.Binding || d.FallbackReason != "invalid_data" || len(d.Selected) != 0 || len(d.Skipped) != 0 {
				t.Fatalf("rows = %#v, fallback = %+v", got.Rows, d)
			}
		})
	}
}
