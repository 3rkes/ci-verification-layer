package diff

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	a "github.com/3rkes/ci-verification-layer/api/adapter"
)

func fixture(t *testing.T) (FixtureTransport, a.Change) {
	t.Helper()
	raw, err := os.ReadFile("testdata/pages.json")
	if err != nil {
		t.Fatal(err)
	}
	var tr FixtureTransport
	if err = json.Unmarshal(raw, &tr.Pages); err != nil {
		t.Fatal(err)
	}
	return tr, a.Change{Repo: "example/widgets", PR: "17", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)}
}
func TestFixturePages(t *testing.T) {
	tr, c := fixture(t)
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	var requests []int
	tr.AfterRead = func(got context.Context, binding a.Change, n int) {
		if got != ctx || binding != c {
			t.Fatal("outgoing binding or context changed")
		}
		requests = append(requests, n)
	}
	d, err := tr.ReadDiff(ctx, c)
	want := []a.File{{Status: "deleted", Path: "legacy.go"}, {Status: "renamed", Path: "new.go", OldPath: "old.go"}}
	if !d.Usable(ctx, c, err) || !slices.Equal(d.Files, want) || !slices.Equal(requests, []int{1, 2}) {
		t.Fatalf("diff %v reads %v error %v", d, requests, err)
	}
}
func TestDuplicatePageMembers(t *testing.T) {
	for _, tc := range []struct{ key, prefix string }{
		{"Change", `"Change":{},`},
		{"Repo", `"R\u0065po":"elsewhere",`},
		{"HeadSHA", `"headsha":"stale",`},
		{"Number", `"Number":1,`},
		{"More", `"M\u006fre":true,`},
		{"Truncated", `"Truncated":true,`},
		{"Total", `"Total":0,`},
		{"Files", `"Files":[],`},
		{"status", `"status":"removed",`},
		{"filename", `"file\u006eame":"other.go",`},
		{"previous_filename", `"previous_filename":"other.go",`},
	} {
		t.Run(tc.key, func(t *testing.T) {
			tr, c := fixture(t)
			key := `"` + tc.key + `":`
			raw := strings.Replace(string(tr.Pages[1]), key, tc.prefix+key, 1)
			if raw == string(tr.Pages[1]) || !json.Valid([]byte(raw)) {
				t.Fatal("fixture mutation did not produce the intended JSON")
			}
			tr.Pages[1] = json.RawMessage(raw)
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			d, err := tr.ReadDiff(ctx, c)
			var unusable *UnusableError
			if !errors.As(err, &unusable) || d.Complete || d.Files != nil {
				t.Fatalf("accepted ambiguous page: %+v %v", d, err)
			}
		})
	}
}

func TestUnusablePage(t *testing.T) {
	for name, mutate := range map[string]func(*page){
		"repo":                  func(p *page) { p.Change.Repo = "other" },
		"PR":                    func(p *page) { p.Change.PR = "017" },
		"base":                  func(p *page) { p.Change.BaseSHA = "old" },
		"head":                  func(p *page) { p.Change.HeadSHA = "stale" },
		"sequence":              func(p *page) { p.Number = 1 },
		"missing files":         func(p *page) { p.Files = nil },
		"unknown continuation":  func(p *page) { p.More = nil },
		"unknown completeness":  func(p *page) { p.Truncated = nil },
		"truncated":             func(p *page) { *p.Truncated = true },
		"wrong total":           func(p *page) { *p.Total = 1 },
		"missing rename source": func(p *page) { p.Files[0].Previous = "" },
		"unsafe path":           func(p *page) { p.Files[0].Filename = "../new.go" },
		"unexpected status":     func(p *page) { p.Files[0].Status = "unknown" },
	} {
		t.Run(name, func(t *testing.T) {
			tr, c := fixture(t)
			var p page
			if err := json.Unmarshal(tr.Pages[1], &p); err != nil {
				t.Fatal(err)
			}
			mutate(&p)
			var err error
			tr.Pages[1], err = json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Second)
			defer stop()
			d, err := tr.ReadDiff(ctx, c)
			var unusable *UnusableError
			if !errors.As(err, &unusable) || d.Complete || d.Files != nil {
				t.Fatalf("%+v %v", d, err)
			}
		})
	}
}
func TestContextStopsPagination(t *testing.T) {
	for _, expire := range []bool{false, true} {
		tr, c := fixture(t)
		ctx, stop := context.WithTimeout(context.Background(), 50*time.Millisecond)
		reads := 0
		tr.AfterRead = func(ctx context.Context, _ a.Change, _ int) {
			reads++
			if expire {
				<-ctx.Done()
			} else {
				stop()
			}
		}
		d, err := tr.ReadDiff(ctx, c)
		stop()
		var unusable *UnusableError
		want := context.Canceled
		if expire {
			want = context.DeadlineExceeded
		}
		if reads != 1 || !errors.As(err, &unusable) || !errors.Is(err, want) || d.Complete {
			t.Fatalf("reads %d diff %+v err %v", reads, d, err)
		}
	}
}
