package nightobserver

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

type countingReader struct {
	*fake
	observes, reads int
	readErr         error
}

func (r *countingReader) ObserveFullRun(ctx context.Context, target adapter.Target) (adapter.Observation, error) {
	r.observes++
	return r.fake.ObserveFullRun(ctx, target)
}
func (r *countingReader) ReadRunResults(ctx context.Context, a adapter.Attempt, inv adapter.Inventory) (adapter.Results, error) {
	r.reads++
	results, err := r.fake.ReadRunResults(ctx, a, inv)
	return results, errors.Join(err, r.readErr)
}

func completeRun(f *fake, v run, outcome string) (run, Terminal) {
	v.results.Events = []json.RawMessage{row(v.a, omittedAlias, 1, outcome), row(v.a, selectedAlias, 1, "passed")}
	return v, f.fixed(v.a, Occurrence{omittedAlias, 1}, Occurrence{selectedAlias, 1})
}

func TestPollWithStatusEvidence(t *testing.T) {
	o, f, v := fixture(t)
	checkStatus := func(want ...PollReason) {
		t.Helper()
		r, got, err := o.PollWithStatus(context.Background(), f, f.terminals...)
		if err != nil || !slices.Equal(got, want) || (r.FinalMisses != nil) != (len(want) == 0) || r.FinalMisses != nil && *r.FinalMisses != 0 {
			t.Fatalf("receipt %+v, error %v, reasons %v, want %v", r, err, got, want)
		}
	}
	checkStatus(NoCandidate)
	full, terminal := completeRun(f, v, "passed")
	f.runs = []run{full}
	checkStatus(MissingTerminal)
	f.terminals = []Terminal{f.fixed(v.a, Occurrence{omittedAlias, 1})}
	checkStatus(TerminalMismatch)
	f.terminals = []Terminal{terminal}
	f.runs[0].results.Complete = false
	checkStatus(IncompleteResults)
	f.runs[0].results.Complete = true
	f.runs[0].results.DeliveryComplete = false
	checkStatus(IncompleteDelivery)
	f.runs[0] = full
	checkStatus()
	f.runs = nil
	checkStatus(NoCandidate)

	other := v
	other.a.RunAttemptID = "two"
	other.results.Attempt = other.a
	second, secondTerminal := completeRun(f, other, "passed")
	f.runs = []run{v, other}
	f.terminals = nil
	checkStatus(MissingEvent, MissingExecution, MissingTerminal, MultipleCandidates)
	f.runs = []run{second}
	f.terminals = []Terminal{secondTerminal}
	checkStatus(MultipleCandidates)
}

func TestPollWithStatusRepeatAndErrors(t *testing.T) {
	o, f, v := fixture(t)
	legacy, lf, _ := fixture(t)
	full, terminal := completeRun(f, v, "failed")
	ctx := context.Background()
	var readErr error
	poll := func(reads int, wantErr error, want ...PollReason) {
		t.Helper()
		lf.runs, lf.err = f.runs, f.err
		currentReader := &countingReader{fake: f, readErr: readErr}
		legacyReader := &countingReader{fake: lf, readErr: readErr}
		r, got, err := o.PollWithStatus(ctx, currentReader, f.terminals...)
		old, oldErr := legacy.Poll(ctx, legacyReader, f.terminals...)
		if !reflect.DeepEqual(r, old) || !errors.Is(oldErr, wantErr) || !errors.Is(err, wantErr) || !slices.Equal(got, want) {
			t.Fatalf("status %+v %v %v, legacy %+v %v, want %v %v", r, got, err, old, oldErr, want, wantErr)
		}
		for _, reader := range []*countingReader{currentReader, legacyReader} {
			if reader.observes != 1 || reader.reads != reads {
				t.Fatalf("observes %d reads %d, want 1 and %d", reader.observes, reader.reads, reads)
			}
		}
		if !slices.Equal(r.ObservedMisses, []Miss{{v.a, omittedAlias, 1}}) || (r.FinalMisses != nil) != (len(want) == 0) || r.FinalMisses != nil && *r.FinalMisses != 1 {
			t.Fatalf("unexpected misses %+v", r)
		}
	}
	partial := v
	partial.results.Complete = false
	partial.results.DeliveryComplete = false
	failure := full.results.Events[0]
	partial.results.Events = []json.RawMessage{failure, failure, row(v.a, selectedAlias, 1, "skipped")}
	f.runs = []run{partial, partial}
	poll(1, nil, IncompleteDelivery, IncompleteResults, MissingExecution, MissingTerminal)
	// A skipped event changing to passed would be a conflict. Complete with a retry.
	full.results.Events = []json.RawMessage{failure, partial.results.Events[2], row(v.a, selectedAlias, 2, "passed")}
	terminal.Occurrences = append(terminal.Occurrences, Occurrence{selectedAlias, 2})
	f.terminals = []Terminal{terminal}
	f.runs = []run{full}
	poll(1, nil)
	poll(1, nil)
	f.err = errors.New("observe")
	poll(1, f.err, ObserveError)
	f.err = nil
	readErr = errors.New("read")
	poll(1, readErr, ReadError)
	readErr = nil
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	ctx = cancelled
	poll(0, context.Canceled, ContextDone)
	ctx = context.Background()
	poll(1, nil)
	conflict := full
	conflict.results.Events = slices.Clone(full.results.Events)
	conflict.results.Events[0] = row(v.a, omittedAlias, 1, "passed")
	f.runs = []run{conflict}
	poll(1, nil, ConflictingRedelivery)
	f.runs = []run{full}
	poll(1, nil, ConflictingRedelivery)
}
