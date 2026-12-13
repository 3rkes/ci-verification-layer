//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"
)

const measurementLimit = 4 << 20

// Explicit attestation by the customer job. Support only an unfiltered module run.
func coverageEnabled(args []string) bool {
	if os.Getenv("GOTEST_ISOLATED_COVERAGE") != "customer-full-ci" || os.Getenv("GOFLAGS") != "" {
		return false
	}
	return strings.Join(args, "\x00") == "./..." || strings.Join(args, "\x00") == "-count=1\x00./..."
}

type boundedOutput struct{ data bytes.Buffer }

func (b *boundedOutput) Write(p []byte) (int, error) {
	if len(p) > measurementLimit-b.data.Len() {
		return 0, errors.New("measurement output too large")
	}
	return b.data.Write(p)
}

// A separate process group bounds descendants of go test as well as the driver.
func capture(ctx context.Context, name string, args ...string) ([]byte, bool) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var output boundedOutput
	cmd.Stdout = &output
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	err := cmd.Run()
	return output.data.Bytes(), err == nil && ctx.Err() == nil
}

type localPackage struct {
	Dir, ImportPath   string
	GoFiles, CgoFiles []string
}

var simpleName = regexp.MustCompile(`^[a-zA-Z0-9_.-]+\.go$`)
var topTest = regexp.MustCompile(`^Test([A-Z0-9_][a-zA-Z0-9_]*)?$`)

func relative(root, path string) (string, bool) {
	actual, err := filepath.EvalSymlinks(path)
	rel, e := filepath.Rel(root, actual)
	return rel, err == nil && e == nil && actual == path && filepath.IsLocal(rel)
}

func inventory(ctx context.Context) (string, map[string]localPackage) {
	flags, ok := capture(ctx, "go", "env", "GOFLAGS")
	if !ok || len(bytes.TrimSpace(flags)) != 0 {
		return "", nil
	}
	rootData, ok := capture(ctx, "git", "rev-parse", "--show-toplevel")
	if !ok {
		return "", nil
	}
	root := strings.TrimSuffix(string(rootData), "\n")
	if !filepath.IsAbs(root) {
		return "", nil
	}
	data, ok := capture(ctx, "go", "list", "-json", "./...")
	if !ok {
		return "", nil
	}
	packages := make(map[string]localPackage)
	d := json.NewDecoder(bytes.NewReader(data))
	for {
		var p localPackage
		err := d.Decode(&p)
		if err == io.EOF {
			return root, packages
		}
		if err != nil || p.ImportPath == "" || packages[p.ImportPath].Dir != "" {
			return "", nil
		}
		if _, ok := relative(root, p.Dir); ok && len(p.CgoFiles) == 0 {
			packages[p.ImportPath] = p
		}
	}
}

type traceRow struct{ Action, Package, Test string }

// Require an actual exact run/pass pair. A successful "no tests to run" is insufficient.
func completeTrace(data []byte, pkg, test string) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	started, ran, passed, ended := false, false, false, false
	for {
		var row traceRow
		err := d.Decode(&row)
		if err == io.EOF {
			return started && ended && (test == "" || ran && passed)
		}
		if err != nil || row.Package != pkg || ended || row.Test != "" && row.Test != test {
			return false
		}
		switch row.Action {
		case "start":
			if started || row.Test != "" {
				return false
			}
			started = true
		case "output":
			if !started {
				return false
			}
		case "run":
			if !started || ran || row.Test == "" {
				return false
			}
			ran = true
		case "pass":
			if !started {
				return false
			}
			if row.Test == "" {
				ended = true
			} else if ran && !passed {
				passed = true
			} else {
				return false
			}
		default:
			return false
		}
	}
}

var blockLine = regexp.MustCompile(`^([^:]+):([1-9][0-9]*\.[1-9][0-9]*,[1-9][0-9]*\.[1-9][0-9]* [0-9]+) ([01])$`)

type profile map[string]bool

func readProfile(path string, files map[string]string) profile {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > measurementLimit {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, measurementLimit+1))
	if err != nil || len(data) > measurementLimit || !bytes.HasSuffix(data, []byte("\n")) {
		return nil
	}
	lines := strings.Split(string(data[:len(data)-1]), "\n")
	if len(lines) < 2 || lines[0] != "mode: set" {
		return nil
	}
	blocks := make(profile)
	for _, line := range lines[1:] {
		m := blockLine.FindStringSubmatch(line)
		if m == nil || files[m[1]] == "" {
			return nil
		}
		key := m[1] + ":" + m[2]
		if _, dup := blocks[key]; dup {
			return nil
		}
		blocks[key] = m[3] == "1"
	}
	return blocks
}

func sample(ctx context.Context, pkg localPackage, test string, files map[string]string) profile {
	dir, err := os.MkdirTemp("", "gotest-coverage-*")
	if err != nil {
		return nil
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "fresh.cover")
	pass, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	data, ok := capture(pass, "go", "test", "-json", "-count=1", "-covermode=set", "-coverprofile="+path,
		"-run=^"+regexp.QuoteMeta(test)+"$", pkg.Dir)
	if !ok || !completeTrace(data, pkg.ImportPath, test) {
		return nil
	}
	return readProfile(path, files)
}

func measure(ctx context.Context, root string, pkg localPackage, test string) *[]string {
	if !topTest.MatchString(test) || !safeImport.MatchString(pkg.ImportPath) {
		return nil
	}
	files := make(map[string]string)
	for _, name := range pkg.GoFiles {
		if !simpleName.MatchString(name) {
			return nil
		}
		rel, ok := relative(root, filepath.Join(pkg.Dir, name))
		if !ok || !safePath.MatchString(rel) || len(rel) > 1024 {
			return nil
		}
		files[pkg.ImportPath+"/"+name] = rel
	}
	// Independent no-test inventory detects whole-line truncation and startup coverage.
	base := sample(ctx, pkg, "", files)
	if base == nil {
		return nil
	}
	for _, hit := range base {
		if hit {
			return nil
		}
	}
	got := sample(ctx, pkg, test, files)
	if len(got) != len(base) {
		return nil
	}
	covered := make(map[string]bool)
	for key, hit := range got {
		if _, exists := base[key]; !exists {
			return nil
		}
		if hit {
			file, _, _ := strings.Cut(key, ":")
			covered[files[file]] = true
		}
	}
	paths := make([]string, 0, len(covered))
	for path := range covered {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return &paths
}

var safeImport = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*(/[A-Za-z0-9_][A-Za-z0-9_.-]*)*$`)
var safePath = regexp.MustCompile(`^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)*$`)

// Rewrite native observations into a second private spool. Any recording failure
// leaves the first spool available to publish with every original outcome.
func enrich(source, destination string, obs *observer) bool {
	if obs.children == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	root, packages := inventory(ctx)
	if len(packages) == 0 {
		return false
	}
	f, err := os.Open(source)
	if err != nil {
		return false
	}
	defer f.Close()
	out, err := os.CreateTemp(filepath.Dir(destination), ".gotest-measured-*")
	if err != nil {
		return false
	}
	defer os.Remove(out.Name())
	defer out.Close()
	native := make(map[string]string)
	for key, id := range obs.ids {
		native[id] = key
	}
	measured := false
	d, enc := json.NewDecoder(f), json.NewEncoder(out)
	for {
		var e event
		err := d.Decode(&e)
		if err == io.EOF {
			return measured && ctx.Err() == nil && out.Close() == nil && os.Rename(out.Name(), destination) == nil
		}
		if err != nil {
			return false
		}
		key := native[e.Test]
		pkg, test, _ := strings.Cut(key, ":")
		p, ok := packages[pkg]
		if ok && ctx.Err() == nil && e.Result == "passed" && obs.counts[e.Test] == 1 && !obs.children[key] {
			e.Coverage = measure(ctx, root, p, test)
			measured = measured || e.Coverage != nil
		}
		if enc.Encode(e) != nil {
			return false
		}
	}
}
