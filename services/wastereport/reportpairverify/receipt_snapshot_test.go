package reportpairverify

import (
	"crypto/sha256"
	"strings"
	"testing"
)

type snapshotReader struct {
	*strings.Reader
	mutate func()
}

func (r *snapshotReader) Read(p []byte) (int, error) {
	if r.mutate != nil {
		r.mutate()
		r.mutate = nil
	}
	return r.Reader.Read(p)
}

func TestVerifyOriginalReceiptSnapshot(t *testing.T) {
	const current = "run-1"
	const report = "summary"
	const payload = `{"count":1}`
	text := Receipt{Invocation: current, Role: "text", SHA256: sha256.Sum256([]byte(report))}
	json := Receipt{Invocation: current, Role: "json", SHA256: sha256.Sum256([]byte(payload))}
	stale := sha256.Sum256([]byte("old"))

	check := func(name string, a, b *Receipt, onText, onJSON func(), want bool) {
		t.Run(name, func(t *testing.T) {
			left := Artifact{&snapshotReader{strings.NewReader(report), onText}, a}
			right := Artifact{&snapshotReader{strings.NewReader(payload), onJSON}, b}
			if got := Verify(current, 64, left, right); got != want {
				t.Fatalf("Verify = %v, want %v", got, want)
			}
		})
	}

	a, b := text, json
	a.SHA256 = stale
	check("text repairs own digest", &a, &b, func() { a.SHA256 = text.SHA256 }, nil, false)
	a, b = text, json
	b.SHA256 = stale
	check("json repairs own digest", &a, &b, nil, func() { b.SHA256 = json.SHA256 }, false)
	b = json
	b.Invocation = "old"
	check("text repairs json invocation", &a, &b, func() { b.Invocation = current }, nil, false)
	b = json
	b.SHA256 = stale
	check("text repairs json digest", &a, &b, func() { b.SHA256 = json.SHA256 }, nil, false)

	a, b = text, json
	check("valid originals", &a, &b, func() { a, b = Receipt{}, Receipt{} }, nil, true)
	check("nil text", nil, &json, nil, nil, false)
	check("nil json", &text, nil, nil, nil, false)
	a, b = text, json
	a.Role, b.Role = b.Role, a.Role
	check("swapped roles", &a, &b, nil, nil, false)
}
