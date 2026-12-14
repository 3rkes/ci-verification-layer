package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalExportIndex(t *testing.T) {
	const capture = "capture-17"
	const scope = "fictional-orbit/week-02"
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "orbit", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	txt, js := read("report.txt"), read("report.json")
	change := strings.ReplaceAll
	for _, tc := range []struct{ name, txt, js, coverage string }{
		{"coherent", change(txt, "partial", "complete"), change(js, "partial", "complete"), "complete"},
		{"partial_history", txt, js, "partial"},
		{"unknown_history", change(txt, "partial", "unknown"), change(js, "partial", "unknown"), "unknown"},
		{"missing_pair", "", "", ""},
		{"missing_text", "", js, ""},
		{"missing_json", txt, "", ""},
		{"half_written_text", strings.TrimSuffix(txt, "3\n"), js, ""},
		{"half_written_json", txt, strings.TrimSuffix(js, "}\n"), ""},
		{"stale_capture", change(txt, capture, "capture-16"), change(js, capture, "capture-16"), ""},
		{"previous_scope", change(txt, scope, "fictional-orbit/week-01"), change(js, scope, "fictional-orbit/week-01"), ""},
		{"mixed_text", change(txt, capture, "capture-16"), js, ""},
		{"mixed_json", txt, change(js, scope, "fictional-orbit/week-01"), ""},
		{"wrong_then_expected_scope", txt, change(js, `"scope":`, `"scope":"previous","scope":`), ""},
		{"expected_then_wrong_scope", txt, change(js, `"history":`, `"scope":"previous","history":`), ""},
		{"duplicate_capture", txt, change(js, `"capture":`, `"capture":"capture-17","capture":`), ""},
		{"case_alias", txt, change(js, `"scope"`, `"Scope"`), ""},
		{"unknown_field", txt, change(js, `{`, `{"note":"extra",`), ""},
		{"missing_count", txt, change(js, `,"observed_jobs":3`, ""), ""},
		{"null_count", txt, change(js, `"observed_jobs":3`, `"observed_jobs":null`), ""},
		{"trailing_object", txt, js + "{}", ""},
		{"mixed_counts", change(txt, "jobs: 3", "jobs: 2"), js, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, body := range map[string]string{"report.txt": tc.txt, "report.json": tc.js} {
				if body != "" {
					if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			var index bytes.Buffer
			err := renderIndex([]string{dir, capture, scope}, &index)
			if tc.coverage == "" {
				if err == nil || index.Len() != 0 {
					t.Fatalf("invalid pair produced %q, error %v", index.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			want := "# Local waste report\n\n" +
				"[Text summary](report.txt) gives the observed job count for the requested capture and scope.\n\n" +
				"[Machine-readable report](report.json) exposes the same count and identifiers as JSON.\n\n" +
				"Reported history coverage: " + tc.coverage + ". The links identify the export pair. History completeness requires separate evidence.\n"
			if got := index.String(); got != want {
				t.Errorf("index = %q, want %q", got, want)
			}
		})
	}
}
