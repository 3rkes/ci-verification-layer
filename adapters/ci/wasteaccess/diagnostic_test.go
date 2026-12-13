package wasteaccess

import (
	"encoding/json"
	"strings"
	"testing"
)

type sentinelError struct{ rendered bool }

func (e *sentinelError) Error() string {
	e.rendered = true
	return "fixture-sensitive-sentinel"
}

func TestDiagnosticDiscardsTransportError(t *testing.T) {
	err := new(sentinelError)
	zero := 0
	got := Classify(7, Response{RepositoryID: 7, Status: 200, Complete: true, Runs: &zero}, err)
	body, marshalErr := json.Marshal(got)
	if marshalErr != nil || string(body) != `"unknown"` || strings.Contains(string(body), "fixture-sensitive-sentinel") || err.rendered {
		t.Fatal("transport error was rendered or diagnostic escaped the allowlist")
	}
}
