package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSelectionResponseEncodingFallback(t *testing.T) {
	const narrow = `{"full_suite":false,"confidence":1,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`
	const selected = `{"full_suite":false,"tests":["pick"],"skip_reasons":{"omit":"unchanged"}}`
	const full = `{"full_suite":true}`
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write([]byte(narrow)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	zipped := compressed.String()
	for _, tc := range []struct {
		name       string
		encodings  []string
		body, want string
	}{
		{"plain", nil, narrow, selected},
		{"gzip", []string{"gzip"}, zipped, selected},
		{"unsupported", []string{"br"}, narrow, full},
		{"stacked", []string{"gzip, br"}, narrow, full},
		{"conflicting", []string{"br", "gzip"}, narrow, full},
		{"gzip-first", []string{"gzip", "br"}, zipped, full},
		{"empty-first", []string{"", "br"}, narrow, full},
		{"corrupt-gzip", []string{"gzip"}, zipped[:len(zipped)-1], full},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				for _, coding := range tc.encodings {
					w.Header().Add("Content-Encoding", coding)
				}
				w.Write([]byte(tc.body))
			}))
			defer server.Close()
			args := []string{"-api", server.URL, "-repo", "org/repo", "-base", strings.Repeat("a", 40), "-head", strings.Repeat("b", 40), "-runner", "pytest", "-min-confidence", "1"}
			got, err := json.Marshal(choose(args, strings.NewReader("changed\x00")))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("decision = %s, want %s", got, tc.want)
			}
		})
	}
}
