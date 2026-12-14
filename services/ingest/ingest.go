// Package ingest handles one provider-neutral plugin observation at a time.
package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxBytes = 64 << 10

type Identity struct {
	Repo, HeadSHA, Runner, RunID, RunAttemptID, TestID string
	TestAttempt                                        int64
}

type Event struct {
	Identity
	Result, ObservedAt string
	DurationMS         int64
	Coverage           []string // nil means unmeasured, empty means measured zero paths.
}

type Outcome string

const (
	Accepted  Outcome = "accepted"
	Duplicate Outcome = "duplicate"
	Conflict  Outcome = "conflict"
)

// Writer atomically compares the full event at its identity and retains the first.
// Implementations define the scope and lifetime of their retained observations.
type Writer interface {
	Write(context.Context, Event) (Outcome, error)
}

var ErrInvalid = errors.New("invalid test-events.v1 document")
var ErrTooLarge = errors.New("event exceeds byte limit")

// Handle reads one JSON object and calls w only after validation.
func Handle(ctx context.Context, w Writer, r io.Reader) (Outcome, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > MaxBytes {
		return "", ErrTooLarge
	}
	if !utf8.Valid(data) || !json.Valid(data) || !pairedSurrogates(data) {
		return "", ErrInvalid
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	start, _ := dec.Token()
	if start != json.Delim('{') {
		return "", ErrInvalid
	}
	var e Event
	var version string
	fields := map[string]any{
		"version": &version, "repo": &e.Repo, "head_sha": &e.HeadSHA,
		"runner": &e.Runner, "run_id": &e.RunID, "run_attempt_id": &e.RunAttemptID,
		"test_id": &e.TestID, "test_attempt": (*wireInteger)(&e.TestAttempt),
		"result": &e.Result, "observed_at": &e.ObservedAt,
		"duration_ms": (*wireInteger)(&e.DurationMS), "coverage": &e.Coverage,
	}
	for dec.More() {
		key, _ := dec.Token()
		name := key.(string)
		dst, ok := fields[name]
		if !ok {
			return "", ErrInvalid
		}
		var raw json.RawMessage
		if dec.Decode(&raw) != nil || bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, dst) != nil {
			return "", ErrInvalid
		}
		delete(fields, name)
	}
	delete(fields, "coverage")
	if len(fields) != 0 || version != "test-events.v1" || !e.valid() {
		return "", ErrInvalid
	}
	return w.Write(ctx, e)
}

// JSON Schema treats 1, 1.0 and 1e0 as the same integer. Normalize
// their decimal digits without floating-point rounding or exponent-sized allocation.
type wireInteger int64

func (n *wireInteger) UnmarshalJSON(raw []byte) error {
	token := string(raw)
	if len(token) == 0 || (token[0] != '-' && (token[0] < '0' || token[0] > '9')) {
		return ErrInvalid
	}
	mantissa, exponent, _ := strings.Cut(strings.ToLower(token), "e")
	negative := strings.HasPrefix(mantissa, "-")
	whole, fraction, _ := strings.Cut(strings.TrimPrefix(mantissa, "-"), ".")
	digits := strings.TrimLeft(whole+fraction, "0")
	if digits == "" {
		*n = 0
		return nil
	}
	if negative {
		return ErrInvalid
	}
	var power int64
	if exponent != "" {
		var err error
		power, err = strconv.ParseInt(exponent, 10, 32)
		if err != nil {
			return ErrInvalid
		}
	}
	significant := strings.TrimRight(digits, "0")
	zeros := power - int64(len(fraction)) + int64(len(digits)-len(significant))
	if zeros < 0 || int64(len(significant))+zeros > 19 {
		return ErrInvalid
	}
	value, err := strconv.ParseInt(significant+strings.Repeat("0", int(zeros)), 10, 64)
	if err != nil {
		return ErrInvalid
	}
	*n = wireInteger(value)
	return nil
}

// encoding/json replaces unpaired UTF-16 escapes with U+FFFD. Reject those
// escapes before decoding so two different identities cannot collapse into one.
func pairedSurrogates(data []byte) bool {
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		i++
		if data[i] != 'u' {
			continue
		}
		prefix := strings.ToLower(string(data[i+1 : i+3]))
		i += 4
		if prefix < "d8" || prefix > "df" {
			continue
		}
		if prefix > "db" || i+6 >= len(data) || string(data[i+1:i+3]) != "\\u" {
			return false
		}
		low := strings.ToLower(string(data[i+3 : i+5]))
		if low < "dc" || low > "df" {
			return false
		}
		i += 6
	}
	return true
}

var sha = regexp.MustCompile("^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
var stamp = regexp.MustCompile("^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(?:[.][0-9]+)?Z$")
var drive = regexp.MustCompile("^[a-zA-Z]:")

func clean(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 1024 && strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) < 0
}

func (e Event) valid() bool {
	for _, s := range []string{e.Repo, e.RunID, e.RunAttemptID, e.TestID} {
		if !clean(s) || strings.Trim(s, " \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff") == "" {
			return false
		}
	}
	switch e.Runner {
	case "pytest", "jest", "vitest", "go":
	default:
		return false
	}
	switch e.Result {
	case "passed", "failed", "skipped", "error":
	default:
		return false
	}
	if !sha.MatchString(e.HeadSHA) || e.TestAttempt < 1 || e.DurationMS < 0 || !stamp.MatchString(e.ObservedAt) {
		return false
	}
	if _, err := time.Parse(time.RFC3339Nano, strings.ToUpper(e.ObservedAt)); err != nil {
		return false
	}
	seen := make(map[string]bool, len(e.Coverage))
	for _, p := range e.Coverage {
		if !clean(p) || seen[p] || drive.MatchString(p) || strings.Contains(p, "\\") {
			return false
		}
		for _, part := range strings.Split(p, "/") {
			if part == "" || part == "." || part == ".." {
				return false
			}
		}
		seen[p] = true
	}
	return true
}
