// Package evidenceframe validates a single JSON object before P1 schema decoding.
package evidenceframe

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strconv"
	"unicode/utf8"
)

type readerError struct {
	cause error
}

func (e *readerError) Error() string        { return "failed to read object" }
func (e *readerError) Is(target error) bool { return errors.Is(e.cause, target) }

func absentReader(r io.Reader) bool {
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// ReadObject returns the original bytes, including JSON whitespace, only after
// observing EOF within maxBytes. The caller owns the limit and the schema.
// Reader failures display a fixed message and remain matchable with errors.Is.
func ReadObject(r io.Reader, maxBytes int64) ([]byte, error) {
	if absentReader(r) || maxBytes <= 0 {
		return nil, errors.New("expected a reader and positive byte limit")
	}
	var data bytes.Buffer
	var buf [4096]byte
	remaining := maxBytes
	for {
		size := len(buf)
		if remaining < int64(size) {
			size = int(remaining) + 1 // Probe one byte past the boundary.
		}
		n, err := r.Read(buf[:size])
		if n < 0 || n > size {
			return nil, errors.New("invalid read count")
		}
		if int64(n) > remaining {
			return nil, errors.New("object exceeds byte limit")
		}
		data.Write(buf[:n])
		remaining -= int64(n)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, &readerError{cause: err}
		}
		if n == 0 {
			return nil, io.ErrNoProgress
		}
	}

	raw := data.Bytes()
	if !utf8.Valid(raw) || !json.Valid(raw) {
		return nil, errors.New("expected one UTF-8 JSON value")
	}
	if !validSurrogatePairs(raw) {
		return nil, errors.New("unpaired JSON surrogate")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	first, err := dec.Token()
	if err != nil || first != json.Delim('{') {
		return nil, errors.New("expected JSON object")
	}
	if err := checkKeys(dec); err != nil {
		return nil, err
	}
	return raw, nil
}

// json.Valid guarantees complete escapes inside strings. Check them before
// decoding, since encoding/json replaces unpaired surrogates with U+FFFD.
func validSurrogatePairs(raw []byte) bool {
	wantLow := false
	for i := 0; i < len(raw); {
		if raw[i] != '\\' || raw[i+1] != 'u' {
			if wantLow {
				return false
			}
			if raw[i] == '\\' {
				i++ // Skip the escaped byte, including a second backslash.
			}
			i++
			continue
		}
		unit, _ := strconv.ParseUint(string(raw[i+2:i+6]), 16, 16)
		if wantLow != (0xdc00 <= unit && unit <= 0xdfff) {
			return false
		}
		wantLow = 0xd800 <= unit && unit <= 0xdbff
		i += 6
	}
	return !wantLow
}

// json.Valid has already checked the entire document. Track one key set per
// open object, and a nil set for each array. No recursive calls are needed.
func checkKeys(dec *json.Decoder) error {
	type scope struct {
		keys    map[string]struct{}
		wantKey bool
	}
	object := func() scope { return scope{keys: make(map[string]struct{}), wantKey: true} }
	stack := []scope{object()}
	for len(stack) > 0 {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		top := &stack[len(stack)-1]
		if token == json.Delim('}') || token == json.Delim(']') {
			stack = stack[:len(stack)-1]
			continue
		}
		if top.wantKey {
			key, ok := token.(string)
			if !ok {
				return errors.New("expected object key")
			}
			if _, exists := top.keys[key]; exists {
				return errors.New("duplicate object key")
			}
			top.keys[key] = struct{}{}
			top.wantKey = false
			continue
		}
		top.wantKey = top.keys != nil
		switch token {
		case json.Delim('{'):
			stack = append(stack, object())
		case json.Delim('['):
			stack = append(stack, scope{})
		}
	}
	return nil
}
