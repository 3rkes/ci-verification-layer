// Package pathchange validates in-memory, repository-relative change records.
package pathchange

import (
	"fmt"
	"io/fs"
	"strings"
	"unicode/utf8"
)

type Status string

const (
	Modified Status = "modified"
	Added    Status = "added"
	Deleted  Status = "deleted"
	Renamed  Status = "renamed"
)

// Change uses selection.v1's path and optional rename source.
type Change struct {
	Status        Status
	Path, OldPath string
}

// Pair identifies the file on each side. An empty side means absent.
type Pair struct{ Before, After string }

// Validate preserves record order and returns no pairs on any error.
func Validate(changes []Change) ([]Pair, error) {
	seen := make(map[string]int)
	pairs := make([]Pair, 0, len(changes))
	for i, c := range changes {
		if c.Status != Renamed && c.OldPath != "" {
			return nil, fmt.Errorf("change %d: unexpected old path", i)
		}
		var p Pair
		switch c.Status {
		case Modified:
			p = Pair{c.Path, c.Path}
		case Added:
			p.After = c.Path
		case Deleted:
			p.Before = c.Path
		case Renamed:
			p = Pair{c.OldPath, c.Path}
		default:
			return nil, fmt.Errorf("change %d: unknown status", i)
		}
		paths := []string{c.Path}
		if c.Status == Renamed {
			paths = append(paths, c.OldPath)
		}
		for _, path := range paths {
			if !validPath(path) {
				return nil, fmt.Errorf("change %d: invalid path", i)
			}
			if prev, ok := seen[path]; ok {
				return nil, fmt.Errorf("change %d: path already used by change %d", i, prev)
			}
			seen[path] = i
		}
		pairs = append(pairs, p)
	}
	return pairs, nil
}

func validPath(s string) bool {
	if s == "." || !fs.ValidPath(s) || utf8.RuneCountInString(s) > 1024 {
		return false
	}
	if len(s) > 1 && s[1] == ':' && (s[0] >= 'A' && s[0] <= 'Z' || s[0] >= 'a' && s[0] <= 'z') {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool { return r == '\\' || r < 32 || r == 127 || r == utf8.RuneError })
}
