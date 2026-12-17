package reportpairverify

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeReport(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReopen(t *testing.T) {
	dir := t.TempDir()
	text, json := filepath.Join(dir, "text"), filepath.Join(dir, "json")
	a, b := artifact("text", "ok\n").Receipt, artifact("json", "{}\n").Receipt
	writeReport(t, text, "ok\n")
	if Reopen("A", 3, text, json, a, b) {
		t.Fatal("accepted missing second file")
	}
	writeReport(t, json, "{}\n")
	if !Reopen("A", 3, text, json, a, b) {
		t.Fatal("rejected matching pair at exact limit")
	}
	if Reopen("A", 2, text, json, a, b) {
		t.Fatal("ignored byte limit")
	}
	if Reopen("B", 3, text, json, a, b) {
		t.Fatal("ignored current invocation")
	}
	stale := *b
	stale.Invocation = "B"
	if Reopen("A", 3, text, json, a, &stale) {
		t.Fatal("accepted stale JSON receipt")
	}
	writeReport(t, json, "{}\n!")
	if Reopen("A", 3, text, json, a, b) {
		t.Fatal("accepted trailing byte")
	}
	replacement := filepath.Join(dir, "replacement")
	writeReport(t, replacement, "[]\n")
	if err := os.Rename(replacement, json); err != nil {
		t.Fatal(err)
	}
	if Reopen("A", 3, text, json, a, b) {
		t.Fatal("accepted same-length replacement")
	}
}

func TestReopenIdentity(t *testing.T) {
	dir := t.TempDir()
	first, second := filepath.Join(dir, "first"), filepath.Join(dir, "second")
	a, b := artifact("text", "{}").Receipt, artifact("json", "{}").Receipt
	writeReport(t, first, "{}")
	writeReport(t, second, "{}")
	if !Reopen("A", 2, first, second, a, b) {
		t.Fatal("rejected distinct files with identical bytes")
	}
	if Reopen("A", 2, first, first, a, b) {
		t.Fatal("accepted same path")
	}
	link := filepath.Join(dir, "alias")
	if err := os.Link(first, link); err != nil {
		t.Fatal(err)
	}
	if Reopen("A", 2, first, link, a, b) {
		t.Fatal("accepted hard link")
	}
}

type countedFile struct {
	*os.File
	closes int
	fail   bool
}

func (f *countedFile) Close() error {
	f.closes++
	err := f.File.Close()
	if f.fail {
		return errors.New("synthetic close failure")
	}
	return err
}

func TestReopenCloses(t *testing.T) {
	dir := t.TempDir()
	text, json := filepath.Join(dir, "text"), filepath.Join(dir, "json")
	writeReport(t, text, "ok")
	writeReport(t, json, "{}")
	for _, tc := range []struct {
		name      string
		failOpen  string
		failClose string
		body      string
		acquired  int
		want      bool
	}{
		{"success", "", "", "ok", 2, true},
		{"first open", text, "", "ok", 0, false},
		{"second open", json, "", "ok", 1, false},
		{"text close", "", text, "ok", 2, false},
		{"json close", "", json, "ok", 2, false},
		{"verification", "", "", "no", 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var files []*countedFile
			open := func(path string) (reportFile, error) {
				if path == tc.failOpen {
					return nil, errors.New("synthetic open failure")
				}
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				file := &countedFile{File: f, fail: path == tc.failClose}
				files = append(files, file)
				return file, nil
			}
			a, b := artifact("text", tc.body).Receipt, artifact("json", "{}").Receipt
			if got := reopen("A", 2, text, json, a, b, open); got != tc.want {
				t.Errorf("reopen = %v, want %v", got, tc.want)
			}
			if len(files) != tc.acquired {
				t.Errorf("opened %d files, want %d", len(files), tc.acquired)
			}
			for _, f := range files {
				if f.closes != 1 {
					t.Errorf("%s closed %d times, want once", f.Name(), f.closes)
				}
			}
		})
	}
}
