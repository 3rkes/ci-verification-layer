package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestInjectedSnapshotSource(t *testing.T) {
	full := "synthetic-actions-v1 " + strings.Repeat("C", 30) + "\n"
	for _, tc := range []struct {
		name   string
		source io.Reader
		want   string
	}{
		{"failed after complete-looking input", io.MultiReader(strings.NewReader(full), iotest.ErrReader(errors.New("private source detail"))), "unavailable"},
		{"partially observed", strings.NewReader(strings.Replace(full, "C", "P", 1)), "partial"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run([]string{"--fixture"}, tc.source, &stdout, &stderr)
			if code != 1 || stdout.String() != "synthetic evidence: "+tc.want+"\n" || stderr.Len() != 0 {
				t.Fatal("unexpected exit status or disclosure on output streams")
			}
		})
	}
}
