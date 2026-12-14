package wasteevidenceledger_test

import (
	"reflect"
	"testing"

	ledger "github.com/3rkes/ci-verification-layer/services/ingest/wasteevidenceledger"
)

func sample(id string, ordinal, seconds int) ledger.Attempt {
	return ledger.Attempt{RunID: "synthetic-run", AttemptID: id, Ordinal: ordinal, Seconds: seconds, Minute: "2000-01-01T00:00Z"}
}

func TestTwoProvenRetrySecondsAndSeparateUnknown(t *testing.T) {
	original, later, unknown := sample("z", 1, 17), sample("a", 2, 2), sample("b", 0, 13)
	want := ledger.Ledger{Original: []ledger.Attempt{original}, Later: []ledger.Attempt{later}, Unknown: []ledger.Attempt{unknown}}
	for _, deliveries := range [][]ledger.Attempt{{later, unknown, original}, {original, later, later, unknown, original, unknown}} {
		if got := ledger.Classify(deliveries); !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}

func TestSameMinuteAndOpaqueIdentityDoNotEstablishOrder(t *testing.T) {
	input := []ledger.Attempt{sample("zz", 0, 1), sample("aa", 0, 2)}
	if got := ledger.Classify(input); !reflect.DeepEqual(got, ledger.Ledger{Unknown: input}) {
		t.Fatal(got)
	}
}

func TestContradictoryEvidenceStaysUnknown(t *testing.T) {
	for _, input := range [][]ledger.Attempt{
		{sample("a", 1, 2), sample("a", 2, 2)},
		{sample("a", 2, 2), sample("b", 2, 2)},
		{sample("a", 2, 2), sample("a", 2, 3)},
		{sample("", 2, 2), sample("b", -1, 2)},
	} {
		if got := ledger.Classify(input); !reflect.DeepEqual(got, ledger.Ledger{Unknown: input}) {
			t.Fatal(got)
		}
	}
}

func TestProviderRunScopesIdentity(t *testing.T) {
	first, later := sample("a", 1, 1), sample("a", 3, 2)
	later.RunID = "synthetic-other"
	missing := later
	missing.RunID = ""
	want := ledger.Ledger{Original: []ledger.Attempt{first}, Later: []ledger.Attempt{later}, Unknown: []ledger.Attempt{missing}}
	if got := ledger.Classify([]ledger.Attempt{first, missing, later}); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
