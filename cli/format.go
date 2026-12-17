package main

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"
)

// A row binds an opaque decision ID to a discovered file (Go package directory)
// and exact full runner name. Only local discovery supplies runner arguments.
type testRef struct{ file, name string }

var safePath = regexp.MustCompile("^[a-zA-Z0-9_./-]+$")
var pyName = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*::)*[A-Za-z_][A-Za-z0-9_]*(\[[^\[\]:]+\])?$`)
var goName = regexp.MustCompile(`^Test([A-Z0-9_][A-Za-z0-9_]*)?$`)

func formatInventory(runner, filename string, d decision) decision {
	full := decision{Full: true}
	info, err := os.Stat(filename)
	if err != nil || !info.Mode().IsRegular() {
		return full
	}
	f, err := os.Open(filename)
	if err != nil {
		return full
	}
	defer f.Close()
	data, ok := bounded(f)
	var rows [][]string
	if !ok || json.Unmarshal(data, &rows) != nil {
		return full
	}
	return format(runner, rows, d)
}

func validRef(runner string, r testRef) bool {
	if !safePath.MatchString(r.file) || path.IsAbs(r.file) || path.Clean(r.file) != r.file ||
		r.file == ".." || strings.HasPrefix(r.file, "../") || strings.Contains(r.file, "...") {
		return false
	}
	if len(r.name) > 4096 || len(r.file) > 4096 || strings.TrimSpace(r.name) == "" || strings.IndexFunc(r.name, func(c rune) bool { return c < 32 || c > 126 }) >= 0 {
		return false
	}
	switch runner {
	case "pytest":
		return strings.HasSuffix(r.file, ".py") && pyName.MatchString(r.name)
	case "go":
		parts := strings.Split(r.name, "/")
		for _, p := range parts {
			if p == "" || strings.Contains(p, " ") {
				return false
			}
		}
		return !strings.HasSuffix(r.file, ".go") && goName.MatchString(parts[0])
	case "jest", "vitest":
		return r.file != "."
	}
	return false
}

func format(runner string, rows [][]string, d decision) decision {
	full := decision{Full: true}
	if d.Full || len(d.Tests) == 0 || len(rows) != len(d.Tests)+len(d.Reasons) {
		return full
	}
	refs := map[string]testRef{}
	pathSpelling := map[string]string{}
	foldedPaths := map[string]string{}
	ambiguous := map[testRef]bool{}
	foldedNames := map[testRef]bool{}
	unique := map[testRef]bool{}
	for _, row := range rows {
		if len(row) != 3 || !validID(row[0]) {
			return full
		}
		ref := testRef{row[1], row[2]}
		if _, ok := refs[row[0]]; ok || !validRef(runner, ref) || unique[ref] {
			return full
		}
		refs[row[0]] = ref
		unique[ref] = true
		// Paths are ASCII. An empty spelling marks multiple distinct paths
		// that could resolve to one file or package on this checkout.
		foldedPath := strings.ToLower(ref.file)
		if previous, seen := pathSpelling[foldedPath]; seen && previous != ref.file {
			pathSpelling[foldedPath] = ""
		} else {
			pathSpelling[foldedPath] = ref.file
		}
		if runner == "vitest" {
			foldedPaths[ref.file] = foldedPath
		}
		switch runner {
		case "jest", "vitest":
			folded := testRef{ref.file, strings.ToLower(ref.name)}
			if foldedNames[folded] {
				ambiguous[folded] = true
			}
			foldedNames[folded] = true
		case "go", "pytest":
			// A parent selector can also select descendants or all parameter cases.
			for i, c := range ref.name {
				if (runner == "go" && c == '/') || (runner == "pytest" && (c == '[' || strings.HasPrefix(ref.name[i:], "::"))) {
					ambiguous[testRef{ref.file, ref.name[:i]}] = true
				}
			}
		}
	}
	for id := range d.Reasons {
		if _, ok := refs[id]; !ok {
			return full
		}
	}
	selected := map[string][]string{}
	for _, id := range d.Tests {
		ref, ok := refs[id]
		if !ok || pathSpelling[strings.ToLower(ref.file)] != ref.file {
			return full
		}
		key := ref
		if runner == "jest" || runner == "vitest" {
			key.name = strings.ToLower(ref.name)
		}
		if ambiguous[key] {
			return full
		}
		if runner == "go" {
			for i, c := range ref.name {
				if c == '/' && unique[testRef{ref.file, ref.name[:i]}] {
					return full
				}
			}
		}
		selected[ref.file] = append(selected[ref.file], ref.name)
	}
	return runnerArguments(runner, selected, foldedPaths, d)
}

func runnerArguments(runner string, selected map[string][]string, foldedPaths map[string]string, d decision) decision {
	files := make([]string, 0, len(selected))
	for file := range selected {
		files = append(files, file)
	}
	sort.Strings(files)
	// Bound comparisons for large or deliberately ambiguous inventories.
	const maxComparisons = 1000000
	if runner == "vitest" && len(selected) > maxComparisons/len(foldedPaths) {
		return decision{Full: true}
	}
	var nodes []string
	for _, file := range files {
		names := selected[file]
		sort.Strings(names)
		if runner == "vitest" {
			// Vitest matches positional filters as case-insensitive substrings.
			for other, folded := range foldedPaths {
				if other != file && strings.Contains(folded, foldedPaths[file]) {
					return decision{Full: true}
				}
			}
		}
		var patterns []string
		for _, name := range names {
			switch runner {
			case "pytest":
				nodes = append(nodes, "./"+file+"::"+name)
			case "jest", "vitest":
				patterns = append(patterns, regexp.QuoteMeta(name))
			case "go":
				parts := strings.Split(name, "/")
				for i, p := range parts {
					parts[i] = "^" + regexp.QuoteMeta(p) + "$"
				}
				// Go 1.23 splits top-level alternatives into independent slash paths.
				patterns = append(patterns, strings.Join(parts, "/"))
			}
		}
		pattern := "^(?:" + strings.Join(patterns, "|") + ")$"
		switch runner {
		case "go":
			pkg := "./" + file
			if file == "." {
				pkg = "."
			}
			d.Argv = append(d.Argv, []string{"test", "-run", strings.Join(patterns, "|"), "-count=1", pkg})
		case "jest":
			d.Argv = append(d.Argv, []string{"--runTestsByPath", "--testNamePattern=" + pattern, "--", "./" + file})
		case "vitest":
			d.Argv = append(d.Argv, []string{"run", "--testNamePattern=" + pattern, "./" + file})
		}
	}
	if len(nodes) > 0 {
		d.Argv = [][]string{append([]string{"--"}, nodes...)}
	}
	return d
}
