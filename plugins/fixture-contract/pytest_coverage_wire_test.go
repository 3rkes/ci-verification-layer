package contract

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"
)

// Synthetic coordinator identity only. v1 has no job execution field.
const pytestJobID = "fixture-pytest-job-11"

type pytestObservation struct {
	jobID string
	event
}

func pytestObservations(extra ...coverageDelivery) []pytestObservation {
	trace := joinCoverage(coverageTrace{rows(), 1}, append(siblingMeasurements(), extra...))
	var batch []pytestObservation
	for _, e := range trace.events {
		batch = append(batch, pytestObservation{pytestJobID, e})
	}
	return batch
}

func encodePytestFixture(v authority, batch []pytestObservation) ([]json.RawMessage, error) {
	// Independent ordered ledger, fresh on each call. Never infer retries from the batch.
	want := [...]outcome{
		{key{"civ_11111111111111111111111111111111", 1}, "passed"},
		{key{"civ_22222222222222222222222222222222", 1}, "passed"},
		{key{"civ_22222222222222222222222222222222", 2}, "failed"},
	}
	if !v.Terminal || v.Scope != job() || v.Scope.Runner != "pytest" ||
		!maps.Equal(v.Catalog, collected()) ||
		v.EventVersion != "test-events.v1" || !slices.Equal(v.Attempts, want[:]) || len(batch) != len(want) {
		return nil, errors.New("incomplete pytest fixture or invalid binding")
	}
	for i, e := range batch {
		if e.jobID != pytestJobID || e.Repo != v.Scope.Repo || e.Run != v.Scope.Run ||
			e.Attempt != v.Scope.Attempt || e.Head != v.Scope.Head || e.Runner != v.Scope.Runner ||
			e.Version != v.EventVersion || e.outcome != want[i] {
			return nil, errors.New("unexpected pytest job or occurrence")
		}
	}

	wire := make([]json.RawMessage, len(batch))
	for i, observation := range batch {
		data, err := json.Marshal(observation.event)
		if err != nil {
			return nil, err
		}
		if _, err := pytestWireCoverage(data); err != nil {
			return nil, err
		}
		wire[i] = data
	}
	return wire, nil
}

// Inspect the optional array before decoding into *([]string), which loses null.
func pytestWireCoverage(data []byte) (json.RawMessage, error) {
	var row struct{ Coverage json.RawMessage }
	if err := json.Unmarshal(data, &row); err != nil {
		return nil, err
	}
	if row.Coverage != nil && row.Coverage[0] != '[' {
		return nil, errors.New("test-events.v1 coverage must be an array when present")
	}
	return row.Coverage, nil
}

func TestPytestCoverageWire(t *testing.T) {
	v := trust(t)
	retry := measurement(b, 2, []string{"src/retry.py", "src/shared.py"})
	stale := retry
	stale.attempt = "attempt-2"
	conflict := measurement(b, 2, []string{"src/second.py"})
	for _, tc := range []struct {
		name       string
		deliveries []coverageDelivery
		retryJSON  string
	}{
		{"MeasuredPathsAndLiteralEmptyB1", []coverageDelivery{retry}, `["src/retry.py","src/shared.py"]`},
		{"MissingCoverageOmitsB2Field", nil, ""},
		{"ForeignAttemptOmitsB2Field", []coverageDelivery{stale}, ""},
		{"ConflictOmitsB2Field", []coverageDelivery{retry, conflict}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire, err := encodePytestFixture(v, pytestObservations(tc.deliveries...))
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range []string{`["src/selected.py"]`, "[]", tc.retryJSON} {
				got, err := pytestWireCoverage(wire[i])
				if err != nil || string(got) != want {
					t.Fatalf("row %d coverage = %q, error %v, want %q", i, got, err, want)
				}
			}
		})
	}
	t.Run("RejectNullV1", func(t *testing.T) {
		batch := pytestObservations(retry)
		batch[1].Coverage = new([]string) // non-nil pointer to nil slice encodes as null
		if _, err := encodePytestFixture(v, batch); err == nil {
			t.Fatal("accepted null coverage")
		}
	})
	for name, mutate := range map[string]func([]pytestObservation){
		"MixedJobs":       func(x []pytestObservation) { x[2].jobID = "another-job" },
		"WrongID":         func(x []pytestObservation) { x[2].ID = a },
		"WrongOrdinal":    func(x []pytestObservation) { x[2].N = 1 },
		"WrongOutcome":    func(x []pytestObservation) { x[2].Result = "passed" },
		"WrongRunAttempt": func(x []pytestObservation) { x[2].Attempt = "attempt-2" },
	} {
		t.Run(name, func(t *testing.T) {
			batch := pytestObservations(retry)
			mutate(batch)
			if wire, err := encodePytestFixture(v, batch); err == nil || wire != nil {
				t.Fatal("encoded invalid occurrence")
			}
		})
	}
	t.Run("RejectMissingB2WithBothAliases", func(t *testing.T) {
		batch := pytestObservations(retry)[:2]
		if batch[0].ID != a || batch[1].ID != b {
			t.Fatal("expected both aliases")
		}
		if wire, err := encodePytestFixture(v, batch); err == nil || wire != nil {
			t.Fatal("encoded incomplete ledger")
		}
	})
}

func TestPytestWireRequiresExactCatalog(t *testing.T) {
	const c = "civ_33333333333333333333333333333333"
	observations := func() []pytestObservation {
		return pytestObservations(measurement(b, 2, []string{"src/retry.py", "src/shared.py"}))
	}
	for _, tc := range []struct {
		name    string
		catalog map[string]string
	}{
		{"MissingB", map[string]string{a: "selected"}},
		{"UnobservedC", map[string]string{a: "selected", b: "skipped", c: "skipped"}},
		{"SwappedPartitions", map[string]string{a: "skipped", b: "selected"}},
		{"NilCatalog", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, before := trust(t), trust(t)
			v.Catalog = maps.Clone(tc.catalog)
			before.Catalog = tc.catalog
			batch := observations()
			wire, err := encodePytestFixture(v, batch)
			if err == nil || wire != nil {
				t.Error("invalid catalog must return an error and nil wire")
			}
			if !reflect.DeepEqual(v, before) || !reflect.DeepEqual(batch, observations()) {
				t.Error("encoder modified the authority or observations")
			}
		})
	}

	v := trust(t)
	v.Catalog = collected()
	batch := observations()
	wire, err := encodePytestFixture(v, batch)
	if err != nil || len(wire) != 3 {
		t.Fatalf("encoded %d rows, error %v, want three rows", len(wire), err)
	}
	events := make([]event, len(wire))
	for i, data := range wire {
		if err := json.Unmarshal(data, &events[i]); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(events[i], batch[i].event) {
			t.Fatalf("row %d changed during JSON round trip", i)
		}
	}
	if got, err := pytestWireCoverage(wire[1]); err != nil || string(got) != "[]" {
		t.Fatalf("B1 coverage = %q, error %v, want []", got, err)
	}
	if got, err := pytestWireCoverage(wire[2]); err != nil || string(got) != `["src/retry.py","src/shared.py"]` {
		t.Fatalf("B2 coverage = %q, error %v, want measured retry paths", got, err)
	}
	got := reconcile(v, job(), collected(), events)
	if got.total == nil || *got.total != 1 || len(got.confirmed) != 1 ||
		!reflect.DeepEqual(got.confirmed[key{b, 2}], events[2]) {
		t.Fatal("expected only the measured B2 failure to be confirmed")
	}
}
