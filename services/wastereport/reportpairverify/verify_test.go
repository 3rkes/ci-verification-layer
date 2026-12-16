package reportpairverify

import (
	"crypto/sha256"
	"errors"
	"io"
	"strings"
	"testing"
)

func artifact(role, body string) Artifact {
	return Artifact{strings.NewReader(body), &Receipt{"A", role, sha256.Sum256([]byte(body))}}
}

func TestVerifyPair(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Artifact, *Artifact)
		want bool
	}{
		{"current", func(a, b *Artifact) {}, true},
		{"swapped", func(a, b *Artifact) { *a, *b = *b, *a }, false},
		{"wrongRole", func(a, b *Artifact) { a.Receipt.Role = "json" }, false},
		{"missingText", func(a, b *Artifact) { a.Reader = nil }, false},
		{"typedNilJSON", func(a, b *Artifact) { b.Reader = (*strings.Reader)(nil) }, false},
		{"missingReceipt", func(a, b *Artifact) { b.Receipt = nil }, false},
		{"modifiedJSON", func(a, b *Artifact) { b.Reader = strings.NewReader("{} ") }, false},
		{"staleIdenticalJSON", func(a, b *Artifact) { b.Receipt.Invocation = "B" }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := artifact("text", "ok\n"), artifact("json", "{}\n")
			tc.edit(&a, &b)
			if got := Verify("A", 3, a, b); got != tc.want {
				t.Fatalf("Verify = %v, want %v", got, tc.want)
			}
		})
	}
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestFinalBytesAndError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"cleanEOF", io.EOF, true},
		{"readFailure", errors.New("synthetic read failure"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := artifact("json", "{}\n")
			b.Reader = readFunc(func(p []byte) (int, error) {
				n := copy(p, "{}\n")
				if sha256.Sum256(p[:n]) != b.Receipt.SHA256 {
					t.Fatal("final bytes differ from original digest")
				}
				return n, tc.err
			})
			if got := Verify("A", 3, artifact("text", "ok\n"), b); got != tc.want {
				t.Fatalf("Verify = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExactLimitAndTrailingByte(t *testing.T) {
	const limit = 8192
	body := strings.Repeat("x", limit)
	for _, suffix := range []string{"", "!"} {
		a := artifact("text", body)
		a.Reader = strings.NewReader(body + suffix)
		if got := Verify("A", limit, a, artifact("json", "{}")); got != (suffix == "") {
			t.Fatalf("suffix %q: Verify = %v", suffix, got)
		}
	}
}

func TestNoProgress(t *testing.T) {
	a := artifact("text", "ok")
	calls := 0
	a.Reader = readFunc(func([]byte) (int, error) {
		calls++
		if calls > 1 {
			t.Fatal("retried stalled reader")
		}
		return 0, nil
	})
	if Verify("A", 3, a, artifact("json", "{}")) || calls != 1 {
		t.Fatal("expected rejection on the first stalled read")
	}
}
