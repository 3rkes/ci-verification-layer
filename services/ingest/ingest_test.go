package ingest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// One fake per test or benchmark iteration. The map is also the local queue.
type memoryQueue struct {
	mu    sync.Mutex
	first map[Identity]Event
}

func (q *memoryQueue) Write(ctx context.Context, e Event) (Outcome, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	prev, ok := q.first[e.Identity]
	if !ok {
		q.first[e.Identity] = e
		return Accepted, nil
	}
	if reflect.DeepEqual(prev, e) {
		return Duplicate, nil
	}
	return Conflict, nil
}

func deliveries(t testing.TB) []json.RawMessage {
	t.Helper()
	data, err := os.ReadFile("testdata/launch-events/deliveries.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err = json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	return rows
}

var sequence = []Outcome{Accepted, Duplicate, Conflict, Accepted, Accepted}

func runSequence(t testing.TB, rows []json.RawMessage) {
	q := memoryQueue{first: make(map[Identity]Event)}
	for i, row := range rows {
		got, err := Handle(context.Background(), &q, bytes.NewReader(row))
		if err != nil || got != sequence[i] {
			t.Fatalf("row %d: %q, %v", i, got, err)
		}
	}
	if len(q.first) != 3 {
		t.Fatal("wrong retained count")
	}
	for id, e := range q.first {
		if id.RunAttemptID == "attempt-1" && id.TestAttempt == 1 && (e.Result != "failed" || e.DurationMS != 25 || e.Coverage != nil) {
			t.Fatal("original changed")
		}
	}
}
func TestLaunchSequence(t *testing.T) { runSequence(t, deliveries(t)) }
func BenchmarkLaunchSequence(b *testing.B) {
	rows := deliveries(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		runSequence(b, rows)
	}
}

func TestConcurrentRetries(t *testing.T) {
	rows := deliveries(t)
	q := memoryQueue{first: make(map[Identity]Event)}
	start := make(chan struct{})
	results := make(chan Outcome, 64)
	for i := 0; i < 64; i++ {
		row := rows[(i%2)*2]
		go func() {
			<-start
			got, err := Handle(context.Background(), &q, bytes.NewReader(row))
			if err != nil {
				t.Error(err)
			}
			results <- got
		}()
	}
	close(start)
	counts := map[Outcome]int{}
	for i := 0; i < 64; i++ {
		counts[<-results]++
	}
	if counts[Accepted] != 1 || counts[Duplicate] != 31 || counts[Conflict] != 32 || len(q.first) != 1 {
		t.Fatal(counts)
	}
}
func TestValidation(t *testing.T) {
	row := deliveries(t)[0]
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(row, &fields); err != nil {
		t.Fatal(err)
	}
	reject := func(data []byte, want error) {
		t.Helper()
		q := memoryQueue{first: make(map[Identity]Event)}
		got, err := Handle(context.Background(), &q, bytes.NewReader(data))
		if got != "" || !errors.Is(err, want) || len(q.first) != 0 {
			t.Fatalf("got %q, %v for %.100s", got, err, data)
		}
	}
	for name, raw := range fields {
		delete(fields, name)
		data, _ := json.Marshal(fields)
		reject(data, ErrInvalid)
		fields[name] = raw
	}
	for name, values := range map[string][]string{
		"coverage":    {`null`, `[null]`, `["a","a"]`, `["C:a"]`, `["../a"]`, `["a//b"]`, `["/a"]`, `["a\\b"]`},
		"observed_at": {`"2026-02-30T12:00:00Z"`, `"2026-01-01T00:00:00+00:00"`},
		"repo":        {`" "`, `"x\u007f"`, `"\ud800"`}, "head_sha": {`"abc"`}, "test_attempt": {"0"}, "duration_ms": {"-1", "null", "1.5"}, "runner": {`"bash"`}, "result": {`"unknown"`}, "version": {`"v0"`}, "REPO": {`"other"`},
	} {
		prev, ok := fields[name]
		for _, v := range values {
			fields[name] = json.RawMessage(v)
			data, _ := json.Marshal(fields)
			reject(data, ErrInvalid)
		}
		if ok {
			fields[name] = prev
		} else {
			delete(fields, name)
		}
	}
	reject(append([]byte(`{"repo":"other",`), row[1:]...), ErrInvalid)
	reject(append(bytes.Clone(row), '1'), ErrInvalid)
	reject(bytes.Repeat([]byte(" "), MaxBytes+1), ErrTooLarge)
	padded := append(bytes.Clone(row), bytes.Repeat([]byte(" "), MaxBytes-len(row))...)
	q := memoryQueue{first: make(map[Identity]Event)}
	if got, err := Handle(context.Background(), &q, bytes.NewReader(padded)); got != Accepted || err != nil {
		t.Fatal(got, err)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(context.Context, Event) (Outcome, error) { return "", w.err }
func TestWriterFailure(t *testing.T) {
	errFull := errors.New("full")
	got, err := Handle(context.Background(), failingWriter{errFull}, strings.NewReader(string(deliveries(t)[0])))
	if got != "" || !errors.Is(err, errFull) {
		t.Fatal(got, err)
	}
}

func TestIntegralNumbers(t *testing.T) {
	row := deliveries(t)[0]
	q := memoryQueue{first: make(map[Identity]Event)}
	for i, number := range []string{"1", "1.00", "10e-1", "0.001E+3"} {
		data := bytes.Replace(row, []byte(`"test_attempt": 1`), []byte(`"test_attempt": `+number), 1)
		want := Duplicate
		if i == 0 {
			want = Accepted
		}
		if got, err := Handle(context.Background(), &q, bytes.NewReader(data)); got != want || err != nil {
			t.Fatal(number, got, err)
		}
	}
}

func TestIdentityAndEvidence(t *testing.T) {
	row := deliveries(t)[0]
	q := memoryQueue{first: make(map[Identity]Event)}
	put := func(data []byte, want Outcome) {
		t.Helper()
		got, err := Handle(context.Background(), &q, bytes.NewReader(data))
		if got != want || err != nil {
			t.Fatal(got, err, want)
		}
	}
	put(row, Accepted)
	for _, tc := range []struct {
		field string
		value any
		want  Outcome
	}{
		{"repo", "other/repo", Accepted}, {"head_sha", strings.Repeat("c", 64), Accepted},
		{"runner", "jest", Accepted}, {"run_id", "other", Accepted}, {"run_attempt_id", "other", Accepted},
		{"test_id", "other", Accepted}, {"test_attempt", 2, Accepted},
		{"result", "error", Conflict}, {"duration_ms", 26, Conflict},
		{"observed_at", "2026-11-01T10:00:01Z", Conflict}, {"coverage", []string{}, Conflict},
	} {
		var fields map[string]any
		if err := json.Unmarshal(row, &fields); err != nil {
			t.Fatal(err)
		}
		fields[tc.field] = tc.value
		data, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		put(data, tc.want)
	}
	put(row, Duplicate)
}
