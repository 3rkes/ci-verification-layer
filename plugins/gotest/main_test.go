package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("recording failed") }
func TestObserverFailure(t *testing.T) {
	o := observer{ids: map[string]string{"p:T": "civ_00000000000000000000000000000001"}, out: failedWriter{}, counts: map[string]int{}}
	for _, s := range []string{`{"Action":"pass","Package":"p","Test":"T","Time":"2026-01-01T00:00:00Z","Elapsed":0}` + "\n", "after failure\n"} {
		if n, err := o.Write([]byte(s)); n != len(s) || err != nil {
			t.Fatal(n, err)
		}
	}
	if o.err == nil {
		t.Fatal("missing write failure")
	}
}

func TestUnusableObservation(t *testing.T) {
	for _, line := range []string{"invalid", strings.Repeat("x", 1<<20+1),
		`{"Action":"pass","Package":"p","Test":"T","Elapsed":0}`,
		`{"Action":"pass","Package":"p","Test":"T","Time":"2026-01-01T00:00:00Z"}`,
	} {
		var report bytes.Buffer
		o := observer{ids: map[string]string{"p:T": "civ_00000000000000000000000000000001"}, out: &report, counts: map[string]int{}}
		n, err := o.Write([]byte(line + "\n"))
		if n != len(line)+1 || err != nil || o.err == nil || report.Len() != 0 {
			t.Fatal("incomplete observation was accepted or affected forwarding")
		}
	}
}
