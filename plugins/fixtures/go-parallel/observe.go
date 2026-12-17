// Package goparallel observes only fixed synthetic go test -json fixtures.
package goparallel

import (
	"bufio"
	"encoding/json"
	"strings"
)

type identity struct{ pkg, test string }

type outcome struct {
	Runs       int
	Result     string
	Seconds    float64
	HasElapsed bool
}

type report struct {
	NativeStatus int
	ByAlias      map[string]outcome
	Uncertain    bool
	// Synthetic observations cannot establish either claim.
	CompleteVerified, ZeroMissesVerified bool
}

func observe(records string, nativeStatus int) report {
	aliases := map[identity]string{
		{"p", "TestGroup/item"}:    "a7",
		{"p", "TestGroup/item#01"}: "b4",
		{"q", "TestGroup/item"}:    "c9",
	}
	r := report{NativeStatus: nativeStatus, ByAlias: make(map[string]outcome)}
	for _, alias := range aliases {
		r.ByAlias[alias] = outcome{Result: "unresolved"}
	}
	paused := make(map[string]bool)
	lines := bufio.NewScanner(strings.NewReader(records))
	for lines.Scan() {
		var e struct {
			Package, Test, Action string
			Elapsed               *float64
		}
		if json.Unmarshal(lines.Bytes(), &e) != nil {
			r.Uncertain = true
			continue
		}
		// Parent and package summaries never resolve a child.
		if (e.Package == "p" || e.Package == "q") && (e.Test == "" || e.Test == "TestGroup") {
			continue
		}
		alias, ok := aliases[identity{e.Package, e.Test}]
		if !ok {
			r.Uncertain = true
			continue
		}
		o := r.ByAlias[alias]
		running := o.Runs > 0 && o.Result == "unresolved"
		switch e.Action {
		case "run":
			if running || o.Result == "fail" {
				r.Uncertain = true
				continue
			}
			o = outcome{Runs: o.Runs + 1, Result: "unresolved"}
		case "pause", "cont":
			if !running || paused[alias] != (e.Action == "cont") {
				r.Uncertain = true
				continue
			}
			paused[alias] = e.Action == "pause"
		case "pass", "fail", "skip":
			if !running || paused[alias] {
				r.Uncertain = true
				continue
			}
			o.Result = e.Action
			if e.Elapsed != nil {
				if *e.Elapsed < 0 {
					r.Uncertain = true
				} else {
					o.Seconds = *e.Elapsed
					o.HasElapsed = true
				}
			}
		case "output":
			continue
		default:
			r.Uncertain = true
		}
		r.ByAlias[alias] = o
	}
	for _, o := range r.ByAlias {
		if o.Result == "unresolved" {
			r.Uncertain = true
		}
	}
	r.Uncertain = r.Uncertain || lines.Err() != nil
	return r
}
