package exactdurationrender

import (
	"encoding/json"
	"os"
	"reflect"
	"strconv"
	"strings"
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
	got, err := RenderScoped(p, novemberScope())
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

func novemberScope() Scope {
	return Scope{"r", []string{"2026-11-01T00:00:00Z", "2026-12-01T00:00:00Z"}}
}

func TestBoundNovemberEvidence(t *testing.T) {
	number := func(n int64) *int64 { return &n }
	for _, tc := range []struct {
		name            string
		mutate          func(*Projection, *Scope)
		scoped          bool
		observed, retry string
	}{
		{"same-scope", func(*Projection, *Scope) {}, true, "63", "2"},
		{"missing-expected", func(_ *Projection, s *Scope) { *s = Scope{} }, false, "63", "unknown"},
		{"wrong-repository", func(p *Projection, _ *Scope) { p.Repo = "other" }, false, "63", "unknown"},
		{"missing-window", func(p *Projection, _ *Scope) { p.Window = nil }, false, "63", "unknown"},
		{"different-valid-window", func(p *Projection, _ *Scope) { p.Window[0] = "2026-11-02T00:00:00Z" }, false, "63", "unknown"},
		{"reversed-window", func(p *Projection, s *Scope) {
			p.Window[0], p.Window[1] = p.Window[1], p.Window[0]
			s.Window = p.Window
		}, false, "63", "unknown"},
		{"empty-window", func(p *Projection, s *Scope) { p.Window[1] = p.Window[0]; s.Window = p.Window }, false, "63", "unknown"},
		{"invalid-date", func(p *Projection, s *Scope) { p.Window[0] = "2026-11-31T00:00:00Z"; s.Window = p.Window }, false, "63", "unknown"},
		{"non-utc", func(p *Projection, s *Scope) { p.Window[0] = "2026-11-01T00:00:00+01:00"; s.Window = p.Window }, false, "63", "unknown"},
		{"extra-endpoint", func(p *Projection, s *Scope) { p.Window = append(p.Window, p.Window[1]); s.Window = p.Window }, false, "63", "unknown"},
		{"unsafe-subject", func(p *Projection, s *Scope) { p.Repo = "/private/marker"; s.Repo = p.Repo }, false, "63", "unknown"},
		{"missing-amount", func(p *Projection, _ *Scope) { p.ObservedRetry = nil }, true, "63", "unknown"},
		{"missing-basis", func(p *Projection, _ *Scope) { p.RetryBasis = "" }, true, "63", "unknown"},
		{"unsupported-basis", func(p *Projection, _ *Scope) { p.RetryBasis = "estimated" }, true, "63", "unknown"},
		{"unclassified-row", func(p *Projection, _ *Scope) { p.Jobs[0].IsRetry = nil }, true, "63", "unknown"},
		{"wrong-in-range", func(p *Projection, _ *Scope) { p.ObservedRetry = number(1) }, true, "63", "unknown"},
		{"oversized", func(p *Projection, _ *Scope) { p.ObservedRetry = number(64) }, true, "63", "unknown"},
		{"negative", func(p *Projection, _ *Scope) { p.ObservedRetry = number(-1) }, true, "63", "unknown"},
		{"verified-zero", func(p *Projection, _ *Scope) { *p.Jobs[1].IsRetry = false; p.ObservedRetry = number(0) }, true, "63", "0"},
		{"changed-second-retry", func(p *Projection, _ *Scope) { *p.Jobs[1].Seconds = 3; p.ObservedRetry = number(*p.Jobs[1].Seconds) }, true, "64", "3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, expected := november(t), novemberScope()
			tc.mutate(&p, &expected)
			views, err := RenderScoped(p, expected)
			if err != nil {
				t.Fatal(err)
			}
			// Compare every field, retaining all membership, coverage and unknown controls.
			var want map[string]any
			if err := json.Unmarshal([]byte(read(t, "snapshots/november.json")), &want); err != nil {
				t.Fatal(err)
			}
			wantText := read(t, "snapshots/november.txt")
			if !tc.scoped {
				want["scope"] = nil
				for _, v := range []string{"Repository: r", "Window start (UTC, inclusive): 2026-11-01T00:00:00Z", "Window end (UTC, exclusive): 2026-12-01T00:00:00Z"} {
					label, _, _ := strings.Cut(v, ": ")
					wantText = strings.Replace(wantText, v, label+": unknown", 1)
				}
			}
			for _, f := range []struct{ key, label, old, value string }{{"observed_seconds", "Observed seconds", "63", tc.observed}, {"observed_retry_seconds", "Observed retry seconds", "2", tc.retry}} {
				wantText = strings.Replace(wantText, f.label+": "+f.old+"\n", f.label+": "+f.value+"\n", 1)
				if f.value == "unknown" {
					want[f.key] = nil
				} else {
					n, err := strconv.Atoi(f.value)
					if err != nil {
						t.Fatal(err)
					}
					want[f.key] = float64(n)
				}
			}
			var actual map[string]any
			if err := json.Unmarshal([]byte(views.JSON), &actual); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(actual, want) || views.Text != wantText {
				t.Fatal("native reports differ from the expected scoped evidence")
			}
		})
	}
}
