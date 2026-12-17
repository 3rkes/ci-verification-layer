package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"strconv"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

// Independent #283 expectation. Only bytes marshaled from the replay may leave.
const novemberExpected = `{
  "version": "november-1",
  "repo": "fixture/one",
  "from": "2026-11-01T00:00:00Z",
  "to": "2026-12-01T00:00:00Z",
  "source": "synthetic-replay",
  "resolution_ns": "1000000000",
  "complete": false,
  "reason": "invalid_interval",
  "rows": [
    {"run":"1","attempt":"1","job":"1","start":"2026-11-01T00:00:00Z","end":"2026-11-01T00:01:01Z","duration_ns":"61000000000","duration_reason":null,"retry_class":"first"},
    {"run":"1","attempt":"1","job":"2","start":"2026-11-01T00:00:00Z","end":null,"duration_ns":null,"duration_reason":null,"retry_class":"first"},
    {"run":"1","attempt":"1","job":"3","start":"2026-11-01T00:00:00Z","end":null,"duration_ns":null,"duration_reason":"invalid_interval","retry_class":"first"},
    {"run":"1","attempt":"2","job":"1","start":"2026-11-30T23:59:59Z","end":"2026-12-01T00:00:01Z","duration_ns":"2000000000","duration_reason":null,"retry_class":"retry"}
  ]
}`

type novemberRow struct {
	Run            string  `json:"run"`
	Attempt        string  `json:"attempt"`
	Job            string  `json:"job"`
	Start          string  `json:"start"`
	End            *string `json:"end"`
	DurationNS     *string `json:"duration_ns"`
	DurationReason *string `json:"duration_reason"`
	RetryClass     string  `json:"retry_class"`
}

type novemberDocument struct {
	Version      string        `json:"version"`
	Repo         string        `json:"repo"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Source       string        `json:"source"`
	ResolutionNS string        `json:"resolution_ns"`
	Complete     bool          `json:"complete"`
	Reason       string        `json:"reason"`
	Rows         []novemberRow `json:"rows"`
}

func novemberReplay(t *testing.T) (history.Query, history.Result) {
	t.Helper()
	from, err := exactInstant(start, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	q := history.Query{Repo: repo, From: from, To: from.AddDate(0, 0, 30)}
	fake := new(replay)
	r := history.ListJobAttempts(context.Background(), q, fake, true, history.Budget{Requests: 4, Pages: 3, Elapsed: 3 * time.Second})
	if fake.calls != 4 || fake.deliveries != 5 {
		t.Fatal("unexpected replay traversal")
	}
	return q, r
}

func novemberEvidence(q history.Query, r history.Result) (novemberDocument, error) {
	var d novemberDocument
	if q.From.Location() != time.UTC || q.To.Location() != time.UTC || r.Calls != 4 || r.Complete || r.Reason != string(history.InvalidInterval) || len(r.Records) != 4 {
		return d, errScope
	}
	const resolution = time.Second
	d = novemberDocument{Version: "november-1", Repo: q.Repo, From: q.From.Format(time.RFC3339Nano), To: q.To.Format(time.RFC3339Nano), Source: "synthetic-replay", ResolutionNS: strconv.FormatInt(int64(resolution), 10), Complete: r.Complete, Reason: "invalid_interval"}
	retry := history.Key{Run: 1, Attempt: 2, Job: 1}
	for _, v := range r.Records {
		k := v.Key
		if v.Repo != q.Repo || v.Workflow != "wf" || v.Job.Status != "completed" || v.Job.Runner != "linux" || v.Job.ID != strconv.Itoa(k.Job) {
			return d, errRoster
		}
		row := novemberRow{Run: strconv.Itoa(k.Run), Attempt: strconv.Itoa(k.Attempt), Job: strconv.Itoa(k.Job), Start: v.Job.Start, RetryClass: "first"}
		if v.Repo == "fixture/one" && k == retry {
			row.RetryClass = "retry"
		}
		switch v.DurationReason {
		case "":
		case history.InvalidInterval:
			reason := "invalid_interval"
			row.DurationReason = &reason
		default:
			return d, errRoster
		}
		begin, err := exactInstant(v.Job.Start, resolution)
		if err != nil {
			return d, err
		}
		if v.Job.End != "" {
			end, err := exactInstant(v.Job.End, resolution)
			if err != nil {
				return d, err
			}
			ns, err := exactElapsed(begin, end)
			if err != nil {
				return d, err
			}
			duration := strconv.FormatInt(ns, 10)
			row.End = &v.Job.End
			row.DurationNS = &duration
		}
		d.Rows = append(d.Rows, row)
	}
	return d, nil
}

// Compare the entire encoding before any write, including nulls and key order.
func novemberBytes(d novemberDocument) ([]byte, error) {
	var want bytes.Buffer
	if err := json.Compact(&want, []byte(novemberExpected)); err != nil {
		return nil, err
	}
	b, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	return checkedNovember(b, want.Bytes())
}

func checkedNovember(b, want []byte) ([]byte, error) {
	var compact bytes.Buffer
	if len(b) > 1<<20 || json.Compact(&compact, b) != nil || !bytes.Equal(compact.Bytes(), want) {
		return nil, errRoster
	}
	return b, nil
}

func TestNovemberReaderEvidence(t *testing.T) {
	q, r := novemberReplay(t)
	d, err := novemberEvidence(q, r)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := novemberBytes(d); err != nil {
		t.Fatal(err)
	}
	for name, mutate := range map[string]func(*novemberDocument){
		"repo":      func(x *novemberDocument) { x.Repo = "fixture/two" },
		"from":      func(x *novemberDocument) { x.From = q.From.Add(time.Nanosecond).Format(time.RFC3339Nano) },
		"to":        func(x *novemberDocument) { x.To = q.To.Add(time.Microsecond).Format(time.RFC3339Nano) },
		"missing":   func(x *novemberDocument) { x.Rows = x.Rows[:3] },
		"duplicate": func(x *novemberDocument) { x.Rows[2] = x.Rows[1] },
		"key":       func(x *novemberDocument) { x.Rows[3].Run = "2" },
		"retry":     func(x *novemberDocument) { x.Rows[3].RetryClass = "first" },
		"zero":      func(x *novemberDocument) { zero := "0"; x.Rows[1].DurationNS = &zero },
		"reason":    func(x *novemberDocument) { x.Rows[2].DurationReason = nil },
		"complete":  func(x *novemberDocument) { x.Complete = true },
	} {
		t.Run(name, func(t *testing.T) {
			x := d
			x.Rows = append([]novemberRow(nil), d.Rows...)
			mutate(&x)
			if b, err := novemberBytes(x); err == nil || b != nil {
				t.Fatal("accepted mutation")
			}
		})
	}
	r.Records[0].Job.Start = "2026-11-01T00:00:00.000000001Z"
	if _, err := novemberEvidence(q, r); err == nil {
		t.Fatal("accepted shifted endpoint")
	}
}

func TestNovemberReaderBoundary(t *testing.T) {
	var want bytes.Buffer
	if err := json.Compact(&want, []byte(novemberExpected)); err != nil {
		t.Fatal(err)
	}
	limit := append(want.Bytes(), bytes.Repeat([]byte(" "), 1<<20-want.Len())...)
	if _, err := checkedNovember(limit, want.Bytes()); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{append(limit, ' '), []byte(novemberExpected + "{}"), []byte("{"), nil} {
		if b, err := checkedNovember(bad, want.Bytes()); err == nil || b != nil {
			t.Fatal("accepted invalid stream")
		}
	}
}

var novemberReader = flag.Bool("november-reader", false, "write the fixed November replay to inherited FD 3")

// Invoke the compiled test binary once with -test.run '^TestNovemberReaderBridge$'
// and -november-reader. The parent supplies a private pipe and requires EOF
// and successful child exit. Go test logs stay on the standard streams.
func TestNovemberReaderBridge(t *testing.T) {
	if !*novemberReader {
		return
	}
	d, err := novemberEvidence(novemberReplay(t))
	if err != nil {
		t.Fatal(err)
	}
	b, err := novemberBytes(d)
	if err != nil {
		t.Fatal(err)
	}
	out := os.NewFile(3, "november-reader")
	if out == nil {
		t.Fatal("missing November pipe")
	}
	n, writeErr := out.Write(b)
	closeErr := out.Close()
	if writeErr != nil || n != len(b) || closeErr != nil {
		t.Fatalf("November pipe: wrote %d/%d, write %v, close %v", n, len(b), writeErr, closeErr)
	}
}
