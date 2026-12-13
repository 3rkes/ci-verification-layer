package adapter

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSelectionFallback(t *testing.T) {
	c := Change{Repo: "example/widgets", PR: "7", BaseSHA: "base", HeadSHA: "head"}
	d := Diff{Change: c, Complete: true, Files: []File{}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if !d.Usable(ctx, c, nil) {
		t.Fatal("verified empty comparison rejected")
	}
	stale := d
	stale.Change.BaseSHA = "other"
	expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer stop()
	for _, tc := range []struct {
		name string
		ctx  context.Context
		diff Diff
		err  error
	}{
		{"missing page", ctx, Diff{Change: c, Files: []File{}}, nil},
		{"missing files", ctx, Diff{Change: c, Complete: true}, nil},
		{"changed base", ctx, stale, nil},
		{"provider error", ctx, d, errors.New("unavailable")},
		{"late response", expired, d, nil},
		{"missing deadline", context.Background(), d, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.diff.Usable(tc.ctx, c, tc.err) {
				t.Fatal("expected full suite")
			}
		})
	}
}
