//go:build comparison

package diff

import (
	"context"
	"encoding/json"
	a "github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/api/adapter/adaptertest"
	"testing"
)

// The shared harness exposes all four operations through Run. Invoke just its
// comparison group with go test -tags comparison -run '^TestShared$/^comparison$'.
type comparisonOnly struct {
	a.CI
	reader *FixtureTransport
}

func (c comparisonOnly) ReadDiff(ctx context.Context, change a.Change) (a.Diff, error) {
	return c.reader.ReadDiff(ctx, change)
}
func TestShared(t *testing.T) {
	tr, c := fixture(t)
	adaptertest.Run(t, adaptertest.Fixture{CI: comparisonOnly{reader: &tr}, Decision: a.Decision{Change: c}, Pages: func(pages []adaptertest.Page, after func(context.Context)) {
		tr.Pages = nil
		tr.AfterRead = func(ctx context.Context, _ a.Change, _ int) { after(ctx) }
		total := 0
		for _, p := range pages {
			total += len(p.Files)
		}
		if len(pages) > 0 && pages[len(pages)-1].More {
			total++
		}
		for i, p := range pages {
			records := make([]file, 0, len(p.Files))
			for _, f := range p.Files {
				status := f.Status
				if status == "deleted" {
					status = "removed"
				}
				records = append(records, file{Status: status, Filename: f.Path, Previous: f.OldPath})
			}
			data, err := json.Marshal(page{Change: p.Change, Number: i + 1, Total: &total, More: &p.More, Truncated: &p.Truncated, Files: records})
			if err != nil {
				t.Fatal(err)
			}
			tr.Pages = append(tr.Pages, data)
		}
	}})
}
