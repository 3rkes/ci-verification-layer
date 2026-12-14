package exactdurationrender

import (
	"encoding/json"
	"os"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func november(t *testing.T) Projection {
	t.Helper()
	var p Projection
	if err := json.Unmarshal([]byte(read(t, "fixtures/november.json")), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func check(t *testing.T, p Projection, name string, wantMatch bool) {
	t.Helper()
	got, err := Render(p)
	if err != nil {
		t.Fatal(err)
	}
	for ext, view := range map[string]string{"txt": got.Text, "json": got.JSON} {
		want := read(t, "snapshots/"+name+"."+ext)
		if (view == want) != wantMatch {
			t.Errorf("%s snapshot match should be %t; got:\n%s", ext, wantMatch, view)
		}
	}
}

func TestSnapshots(t *testing.T) {
	eight := int64(8)
	for _, tc := range []struct {
		name string
		p    Projection
	}{
		{"november", november(t)},
		{"synthetic-verified-complete", Projection{Complete: true, Jobs: []Job{{Seconds: &eight}}}},
		{"verified-empty", Projection{Complete: true, Jobs: []Job{}}},
		{"partial-empty", Projection{Jobs: []Job{}}},
		// Only the timed row can contribute pricing coverage.
		{"partial-observed", Projection{Jobs: []Job{{Seconds: &eight, Priced: true}, {Priced: true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) { check(t, tc.p, tc.name, true) })
	}
}

func TestRejectChangedSnapshots(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Projection)
	}{
		{"false-completeness", func(p *Projection) { p.Complete = true }},
		{"altered-subtotal", func(p *Projection) { *p.Jobs[0].Seconds++ }},
		{"per-job-minute-rounding", func(p *Projection) {
			for _, j := range p.Jobs {
				if j.Seconds != nil {
					*j.Seconds = (*j.Seconds + 30) / 60 * 60
				}
			}
		}},
		{"dropped-unknown-execution", func(p *Projection) { p.Jobs = p.Jobs[:3] }},
	} {
		t.Run(tc.name, func(t *testing.T) { p := november(t); tc.mutate(&p); check(t, p, "november", false) })
	}
}
