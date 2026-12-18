package evidenceframe_test

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/3rkes/ci-verification-layer/services/wastereport/evidenceframe"
)

func TestReadObjectTypedNilReader(t *testing.T) {
	var absent *strings.Reader
	var r io.Reader = absent
	got, err := evidenceframe.ReadObject(r, 2)
	if got != nil || err == nil || err.Error() != "expected a reader and positive byte limit" {
		t.Fatalf("absent reader returned %q, %v", got, err)
	}

	r = strings.NewReader("{}")
	got, err = evidenceframe.ReadObject(r, 2)
	if err != nil || string(got) != "{}" {
		t.Fatalf("valid reader returned %q, %v", got, err)
	}
}

func TestExactByteBoundary(t *testing.T) {
	const raw = " \n" + `{"é":[{"k":1e999},{"k":null}],"k":{}}` + "\t"
	for name, r := range map[string]io.Reader{
		"fragmented":    iotest.OneByteReader(strings.NewReader(raw)),
		"data with EOF": iotest.DataErrReader(strings.NewReader(raw)),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := evidenceframe.ReadObject(r, int64(len(raw)))
			if err != nil || string(got) != raw {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestOversizeValidPrefix(t *testing.T) {
	r := strings.NewReader("{}" + strings.Repeat(" ", 30))
	got, err := evidenceframe.ReadObject(r, 2)
	if err == nil || got != nil || r.Len() != 29 {
		t.Fatalf("got %q, %v with %d unread bytes", got, err, r.Len())
	}
}

func TestRejectAmbiguousFrame(t *testing.T) {
	for name, raw := range map[string]string{
		"duplicate":       `{"x":1,"x":2}`,
		"nested":          `{"items":[{"x":{},"x":[]}]}`,
		"escaped alias":   `{"items":[{"a":1,"\u0061":2}]}`,
		"trailing object": "{}\n{}",
		"trailing scalar": "{} true",
		"trailing junk":   "{}!",
		"truncated":       `{"x":`,
		"invalid UTF-8":   "{\"x\":\"\xff\"}",
		"array":           "[]",
		"scalar":          "null",
		"empty":           "",
	} {
		t.Run(name, func(t *testing.T) {
			got, err := evidenceframe.ReadObject(strings.NewReader(raw), 128)
			if got != nil || err == nil {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestReadFailureAfterObject(t *testing.T) {
	failure := errors.New("synthetic read failure")
	r := io.MultiReader(strings.NewReader("{}"), iotest.ErrReader(failure))
	got, err := evidenceframe.ReadObject(r, 2)
	if got != nil || !errors.Is(err, failure) {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestReadObjectPrivateReaderFailure(t *testing.T) {
	const want = "failed to read object"
	failure := errors.New("synthetic-private-marker")
	afterObject := func() io.Reader {
		return io.MultiReader(strings.NewReader("{}"), iotest.ErrReader(failure))
	}
	for name, r := range map[string]io.Reader{
		"before bytes":      iotest.ErrReader(failure),
		"with bytes":        iotest.DataErrReader(afterObject()),
		"exact-limit probe": afterObject(),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := evidenceframe.ReadObject(r, 2)
			if got != nil || !errors.Is(err, failure) {
				t.Fatal("expected nil output and a matching reader failure")
			}
			if err.Error() != want || fmt.Sprint(err) != want {
				t.Fatal("expected a fixed reader failure message")
			}
			if errors.Unwrap(err) != nil {
				t.Fatal("reader failure exposed its cause")
			}
		})
	}
}

func TestNestedArrays(t *testing.T) {
	raw := `{"x":` + strings.Repeat("[", 512) + "0" + strings.Repeat("]", 512) + "}"
	got, err := evidenceframe.ReadObject(strings.NewReader(raw), int64(len(raw)))
	if err != nil || string(got) != raw {
		t.Fatalf("got %d bytes, %v", len(got), err)
	}
}

func TestReadObjectRejectsUnpairedSurrogates(t *testing.T) {
	for name, raw := range map[string]string{
		"high key":          `{"private\uD800":1}`,
		"low key":           `{"x":[{"private\udfff":1}]}`,
		"high value":        `{"x":[{"job":"private\uDBFF"}]}`,
		"low value":         `{"x":[{"job":"private\uDC00"}]}`,
		"reversed":          `{"x":"private\udc00\ud800"}`,
		"ordinary text":     `{"x":"private\ud800text"}`,
		"ordinary escape":   `{"x":"private\ud800\u0061"}`,
		"escaped backslash": `{"x":"private\ud800\\udc00"}`,
		"two highs":         `{"x":"private\ud800\ud800\udc00"}`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := evidenceframe.ReadObject(strings.NewReader(raw), int64(len(raw)))
			if got != nil || err == nil || err.Error() != "unpaired JSON surrogate" {
				t.Fatal("expected no bytes and a generic surrogate error")
			}
		})
	}
}

func TestReadObjectPreservesUnicode(t *testing.T) {
	for _, raw := range []string{
		` {"\uD800\udc00":["\udBff\uDFFF\uD83D\uDE00"]} `,
		`{"�":"�"}`,
		`{"\\ud800":"\\udfff"}`,
		`{"x":"\\\ud800\udc00"}`,
	} {
		got, err := evidenceframe.ReadObject(iotest.OneByteReader(strings.NewReader(raw)), int64(len(raw)))
		if err != nil || string(got) != raw {
			t.Fatalf("got %q, %v for %q", got, err, raw)
		}
	}
}
