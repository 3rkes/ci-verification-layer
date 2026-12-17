package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestExportIdentityLines(t *testing.T) {
	var want bytes.Buffer
	if err := renderIndex([]string{filepath.Join("testdata", "orbit"), "capture-17", "fictional-orbit/week-02"}, &want); err != nil {
		t.Fatal(err)
	}

	check := func(t *testing.T, capture, scope string, valid bool) {
		t.Helper()
		dir := t.TempDir()
		data, err := json.Marshal(map[string]any{
			"capture": capture, "scope": scope, "history": "partial", "observed_jobs": 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf("Capture: %s\nScope: %s\nHistory: partial\nObserved jobs: 3\n", capture, scope)
		if err := os.WriteFile(filepath.Join(dir, "report.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "report.txt"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}

		var got bytes.Buffer
		err = renderIndex([]string{dir, capture, scope}, &got)
		if valid {
			if err != nil || got.String() != want.String() {
				t.Fatalf("partial index = %q, error %v, want %q", got.String(), err, want.String())
			}
		} else if err == nil || got.Len() != 0 {
			t.Fatalf("multiline identity produced %q, error %v", got.String(), err)
		}
	}

	t.Run("unicode_partial", func(t *testing.T) {
		check(t, "café-17", "東京/週-02", true)
	})
	for _, tc := range []struct{ name, sep string }{
		{"CR", "\r"}, {"LF", "\n"}, {"CRLF", "\r\n"}, {"VT", "\v"}, {"FF", "\f"},
		{"NEL", "\u0085"}, {"LS", "\u2028"}, {"PS", "\u2029"},
	} {
		t.Run("capture/"+tc.name, func(t *testing.T) {
			check(t, "capture"+tc.sep+"17", "orbit/week", false)
		})
		t.Run("scope/"+tc.name, func(t *testing.T) {
			check(t, "capture-17", "orbit"+tc.sep+"week", false)
		})
	}
}
