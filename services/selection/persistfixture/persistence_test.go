// Package persistfixture exercises the response boundary with synthetic events.
package persistfixture

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type record struct {
	test   string
	reason reasonevidence.Reason
}

func reasons() []record {
	score := 0.125
	return []record{
		{"TestInventory", reasonevidence.Reason{Rule: reasonevidence.OutsideGraph}},
		{"TestReceipt", reasonevidence.Reason{Rule: reasonevidence.ModelScore, Score: &score}},
	}
}

var full = []string{"TestCheckout", "TestInventory", "TestReceipt"}
var subset = []string{"TestCheckout"}

// staged models a write call's effects. Only confirm can publish a batch.
// This fake holds one synthetic decision across retries.
type fakeStore struct {
	staged, durable []record
}

func (s *fakeStore) write(count int, writeErr error) error {
	s.staged = reasons()[:count]
	return writeErr
}

func (s *fakeStore) confirm() bool {
	if !reflect.DeepEqual(s.staged, reasons()) {
		return false
	}
	if s.durable == nil {
		s.durable = slices.Clone(s.staged)
	}
	return reflect.DeepEqual(s.durable, s.staged)
}

// A nil output means no response has escaped. Events carry elapsed virtual
// time so the deadline and a later storage acknowledgement can be delivered
// independently without sleeping.
type attempt struct {
	output []string
	wrote  bool
}

func (a *attempt) complete(err error, confident bool) {
	if a.output != nil {
		return
	}
	if err != nil || !confident {
		a.output = full
		return
	}
	a.wrote = true
}

func (a *attempt) finish(elapsed time.Duration, confirmed bool) {
	if a.output != nil {
		return
	}
	a.output = full
	if a.wrote && elapsed < 3*time.Second && confirmed {
		a.output = subset
	}
}

func expect(t *testing.T, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("output = %v, want %v", got, want)
	}
}

func TestCompleteBatchAndIdenticalRetry(t *testing.T) {
	var s fakeStore
	for i := 0; i < 2; i++ {
		var a attempt
		a.complete(s.write(2, nil), true)
		expect(t, a.output, nil)
		a.finish(3*time.Second-time.Nanosecond, s.confirm())
		expect(t, a.output, subset)
		if !reflect.DeepEqual(s.durable, reasons()) {
			t.Fatalf("attempt %d published %+v", i, s.durable)
		}
	}
}

func TestPartialWriteAndRetry(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"partial_completion", nil}, {"write_error", errors.New("synthetic failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s fakeStore
			var a attempt
			a.complete(s.write(1, tc.err), true)
			a.finish(time.Second, s.confirm())
			expect(t, a.output, full)
			if len(s.staged) != 1 || s.durable != nil {
				t.Fatalf("partial write state = %+v", s)
			}
			var retry attempt
			retry.complete(s.write(2, nil), true)
			expect(t, retry.output, nil)
			retry.finish(time.Second, s.confirm())
			expect(t, retry.output, subset)
			expect(t, a.output, full)
		})
	}
}

func TestFallback(t *testing.T) {
	for _, tc := range []struct {
		name           string
		elapsed        time.Duration
		confident, ack bool
		err            error
	}{
		{"missing_ack", time.Second, true, false, nil},
		{"deadline", 3 * time.Second, true, true, nil},
		{"late_ack", 3*time.Second + time.Nanosecond, true, true, nil},
		{"low_confidence", time.Second, false, true, nil},
		{"error_with_complete_batch", time.Second, true, true, errors.New("synthetic failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var a attempt
			var s fakeStore
			a.complete(s.write(2, tc.err), tc.confident)
			a.finish(tc.elapsed, tc.ack && s.confirm())
			expect(t, a.output, full)
		})
	}
}

func TestTimeoutThenLateAcknowledgement(t *testing.T) {
	var s fakeStore
	var a attempt
	a.complete(s.write(2, nil), true)
	expect(t, a.output, nil)
	a.finish(3*time.Second, false)
	expect(t, a.output, full)
	if !s.confirm() {
		t.Fatal("expected late storage confirmation")
	}
	a.finish(4*time.Second, true)
	expect(t, a.output, full)
}
