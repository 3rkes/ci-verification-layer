// Package reportpairverify checks reopened P1 report bytes against the original
// local writer's receipts. The driver fixes a fresh invocation before rendering,
// reopens both durable outputs, supplies their associated receipts, and owns
// handle closure. Readers must expose the actual end of each artifact: a reader
// truncated at maxBytes would conceal trailing data. The bound is per artifact.
package reportpairverify

import (
	"bytes"
	"crypto/sha256"
	"io"
	"reflect"
	"strings"
)

// Receipt is the trusted writer's record of one output at generation time.
type Receipt struct {
	Invocation string
	Role       string // "text" or "json"
	SHA256     [sha256.Size]byte
}

// Artifact pairs an opened stream with its original receipt.
type Artifact struct {
	Reader  io.Reader
	Receipt *Receipt
}

// Verify consumes each stream from its beginning and accepts only a complete,
// current pair. The caller supplies a positive byte limit and blocking readers
// with appropriate deadlines. All verification failures yield false.
func Verify(current string, maxBytes int64, text, json Artifact) bool {
	return strings.TrimSpace(current) != "" && maxBytes > 0 &&
		matches(current, "text", maxBytes, text) &&
		matches(current, "json", maxBytes, json)
}

func matches(current, role string, remaining int64, a Artifact) bool {
	r := a.Receipt
	if r == nil || r.Invocation != current || r.Role != role || a.Reader == nil {
		return false
	}
	// An interface can contain a nil concrete reader.
	v := reflect.ValueOf(a.Reader)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		if v.IsNil() {
			return false
		}
	}

	h := sha256.New()
	var buf [8192]byte
	for {
		p := buf[:]
		if remaining < int64(len(p)) {
			// Probe one byte beyond the limit, including at an exact boundary.
			p = p[:remaining+1]
		}
		n, err := a.Reader.Read(p)
		if n < 0 || n > len(p) || int64(n) > remaining {
			return false
		}
		h.Write(p[:n])
		remaining -= int64(n)
		if err == io.EOF {
			return bytes.Equal(h.Sum(nil), r.SHA256[:])
		}
		if err != nil || n == 0 {
			return false
		}
	}
}
