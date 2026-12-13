// Package diff reads synthetic, revision-bound GitHub PR file pages offline.
package diff

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
	"time"
	"unicode/utf8"

	a "github.com/3rkes/ci-verification-layer/api/adapter"
)

// UnusableError identifies a failure requiring the ordinary full suite.
type UnusableError struct{ Cause error }

func (e *UnusableError) Error() string { return "unusable PR comparison: " + e.Cause.Error() }
func (e *UnusableError) Unwrap() error { return e.Cause }

type file struct {
	Status   string
	Filename string
	Previous string `json:"previous_filename"`
}

// The envelope records synthetic provider evidence separately from the request.
// Files use the PR files response field names. No source or patch is collected.
type page struct {
	Change    a.Change
	Number    int
	More      *bool
	Truncated *bool
	Total     *int
	Files     []file
}

// FixtureTransport serves fixture responses in request order by page number.
// AfterRead can observe the exact request or cancel it before processing resumes.
type FixtureTransport struct {
	Pages     []json.RawMessage
	AfterRead func(context.Context, a.Change, int)
}

func (t FixtureTransport) read(ctx context.Context, c a.Change, number int) (page, error) {
	var p page
	if number > len(t.Pages) {
		return p, fmt.Errorf("missing page %d", number)
	}
	err := json.Unmarshal(t.Pages[number-1], &p)
	if t.AfterRead != nil {
		t.AfterRead(ctx, c, number)
	}
	return p, err
}

func active(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		return fmt.Errorf("missing decision deadline")
	}
	if !time.Now().Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

func safePath(s string) bool {
	if !fs.ValidPath(s) || s == "." || utf8.RuneCountInString(s) > 1024 || strings.ContainsRune(s, '\\') {
		return false
	}
	if len(s) >= 2 && s[1] == ':' && (s[0] >= 'A' && s[0] <= 'Z' || s[0] >= 'a' && s[0] <= 'z') {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) < 0
}

func (f file) normalized() (a.File, error) {
	status := f.Status
	switch status {
	case "removed":
		status = "deleted"
	case "added", "modified", "renamed":
	default:
		return a.File{}, fmt.Errorf("unknown file status")
	}
	if !safePath(f.Filename) || status == "renamed" && (!safePath(f.Previous) || f.Previous == f.Filename) || status != "renamed" && f.Previous != "" {
		return a.File{}, fmt.Errorf("invalid changed path")
	}
	return a.File{Status: status, Path: f.Filename, OldPath: f.Previous}, nil
}

func (t FixtureTransport) ReadDiff(ctx context.Context, c a.Change) (a.Diff, error) {
	fail := func(err error) (a.Diff, error) { return a.Diff{}, &UnusableError{err} }
	if c.Repo == "" || c.PR == "" || c.BaseSHA == "" || c.HeadSHA == "" {
		return fail(fmt.Errorf("missing comparison identity"))
	}
	files := []a.File{}
	seen := map[string]bool{}
	total := -1
	for number := 1; ; number++ {
		if err := active(ctx); err != nil {
			return fail(err)
		}
		p, err := t.read(ctx, c, number)
		if ctxErr := active(ctx); ctxErr != nil {
			return fail(ctxErr)
		}
		if err != nil {
			return fail(err)
		}
		if p.Change != c || p.Number != number || p.More == nil || p.Truncated == nil || *p.Truncated || p.Files == nil || p.Total == nil || *p.Total < 0 {
			return fail(fmt.Errorf("incomplete or unbound page %d", number))
		}
		if number == 1 {
			total = *p.Total
		}
		if total != *p.Total {
			return fail(fmt.Errorf("changed file count disagrees"))
		}
		for _, record := range p.Files {
			if err := active(ctx); err != nil {
				return fail(err)
			}
			f, err := record.normalized()
			if err != nil {
				return fail(err)
			}
			if seen[f.Path] {
				return fail(fmt.Errorf("repeated file"))
			}
			seen[f.Path] = true
			files = append(files, f)
		}
		if *p.More {
			if len(p.Files) == 0 || len(files) >= total {
				return fail(fmt.Errorf("incoherent continuation"))
			}
			continue
		}
		if len(files) != total || number != len(t.Pages) {
			return fail(fmt.Errorf("incoherent terminal page"))
		}
		if err := active(ctx); err != nil {
			return fail(err)
		}
		return a.Diff{Change: c, Files: files, Complete: true}, nil
	}
}
