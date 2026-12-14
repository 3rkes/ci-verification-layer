package wasteexportroundtriplimits

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type manifest struct {
	Invocation string
	Window     string
	SHA256     string
}

// evidence is the complete consumer-visible result of reloading one fixture pair.
type evidence struct {
	Claim manifest
	State string
	Rows  string
}

func reload(dir string) (evidence, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return evidence{}, err
	}
	var claim manifest
	if err := json.Unmarshal(raw, &claim); err != nil {
		return evidence{}, err
	}
	input, err := os.ReadFile(filepath.Join(dir, "input.ndjson"))
	if err != nil {
		return evidence{}, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(input)) != claim.SHA256 {
		return evidence{Claim: claim, State: "incomplete: input digest mismatch"}, nil
	}
	return evidence{Claim: claim, State: "complete", Rows: string(input)}, nil
}

var current = evidence{
	Claim: manifest{"fixture-current", "2026-11-01/2026-12-01", "da1dadcbd03655a74926a0f1fd9df50f68b2ff6eeb518af7816d51243f1b8e7e"},
	State: "complete",
	Rows:  "{\"test\":\"fixture-alpha\",\"runner_seconds\":7}\n{\"test\":\"fixture-beta\",\"runner_seconds\":11}\n",
}

var previous = evidence{
	Claim: manifest{"fixture-previous", "2026-10-01/2026-11-01", "517d7e9b9d4abfcb6e607d67afc59df3913d1586902b0ac1fed4a5d07a785667"},
	State: "complete",
	Rows:  "{\"test\":\"fixture-prior\",\"runner_seconds\":5}\n",
}

func requireEvidence(t *testing.T, dir string, want evidence) {
	t.Helper()
	got, err := reload(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("reload %s: got %+v, want %+v", dir, got, want)
	}
}

func TestCompletePairReloadsExactEvidence(t *testing.T) {
	requireEvidence(t, "testdata/current", current)
}

func TestTruncatedReloadKeepsClaimAndPreviousEvidence(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"manifest.json", "input.ndjson"} {
		data, err := os.ReadFile(filepath.Join("testdata/current", name))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	requireEvidence(t, dir, current)
	// Drop the final whole row, leaving syntactically valid NDJSON.
	end := bytes.IndexByte([]byte(current.Rows), '\n') + 1
	if err := os.Truncate(filepath.Join(dir, "input.ndjson"), int64(end)); err != nil {
		t.Fatal(err)
	}
	requireEvidence(t, dir, evidence{Claim: current.Claim, State: "incomplete: input digest mismatch"})
	requireEvidence(t, "testdata/previous", previous)
}
