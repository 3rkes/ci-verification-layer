package reportpairverify

import (
	"os"
	"path/filepath"
	"testing"
)

type artifactInfo struct {
	os.FileInfo
	mode os.FileMode
}

func (i artifactInfo) Mode() os.FileMode { return i.mode }
func (i artifactInfo) IsDir() bool       { return i.mode.IsDir() }

type artifactHandle struct {
	*countedFile
	info  os.FileInfo
	reads int
}

func (f *artifactHandle) Stat() (os.FileInfo, error) { return f.info, nil }

func (f *artifactHandle) Read(p []byte) (int, error) {
	f.reads++
	return f.File.Read(p)
}

func TestReopenRegularArtifacts(t *testing.T) {
	dir := t.TempDir()
	text, json := filepath.Join(dir, "text"), filepath.Join(dir, "json")
	writeReport(t, text, "ok")
	writeReport(t, json, "{}")
	a, b := artifact("text", "ok").Receipt, artifact("json", "{}").Receipt
	if !Reopen("A", 2, text, json, a, b) {
		t.Fatal("rejected distinct regular files")
	}

	for _, path := range []string{text, json} {
		for _, tc := range []struct {
			name string
			mode os.FileMode
		}{
			{"pipe", os.ModeNamedPipe},
			{"directory", os.ModeDir},
			{"device", os.ModeDevice},
			{"missing", 0},
		} {
			t.Run(filepath.Base(path)+"/"+tc.name, func(t *testing.T) {
				var files []*artifactHandle
				open := func(name string) (reportFile, error) {
					f, err := os.Open(name)
					if err != nil {
						t.Fatal(err)
					}
					h := &artifactHandle{countedFile: &countedFile{File: f}}
					files = append(files, h)
					h.info, err = f.Stat()
					if err != nil {
						f.Close()
						t.Fatal(err)
					}
					if name == path {
						if tc.mode == 0 {
							h.info = nil
						} else {
							h.info = artifactInfo{h.info, tc.mode}
						}
					}
					return h, nil
				}
				if reopen("A", 2, text, json, a, b, open) {
					t.Error("accepted invalid file metadata")
				}
				if len(files) != 2 {
					t.Errorf("opened %d handles, want 2", len(files))
				}
				for _, f := range files {
					if f.reads != 0 || f.closes != 1 {
						t.Errorf("%s: reads=%d closes=%d, want 0 and 1", f.Name(), f.reads, f.closes)
					}
				}
			})
		}
	}
}
