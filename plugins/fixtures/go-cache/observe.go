// Package gocache models only the fixed, synthetic transcripts in this fixture.
package gocache

import (
	"bufio"
	"encoding/json"
	"regexp"
	"strings"
)

type origin string

const (
	unknown origin = "unknown"
	replay  origin = "replay"
	fresh   origin = "fresh"
)

type key struct{ pkg, test string }

var aliases = map[key]string{
	{"p1", "T1"}: "a13",
	{"p1", "T2"}: "a29",
	{"p2", "T1"}: "b41",
}

type outcome struct {
	action       string
	source       origin
	freshSeconds *float64
}

// No coverage, inventory or selection evidence exists in this fixture.
// A local observation cannot establish completeness or a miss count.
type observation struct {
	nativeStatus int
	rows         map[string]outcome
}

type event struct {
	Package, Test, Action, Output string
	Elapsed                       *float64
}

type pending struct {
	rows               map[string]event
	summary            origin
	terminal, expected string
	invalid            bool
}

var duration = regexp.MustCompile("^[0-9]+[.][0-9]+s\\n$")

func summary(e event) origin {
	if e.Output == "ok  \t"+e.Package+"\t(cached)\n" {
		return replay
	}
	for _, prefix := range []string{"ok  \t", "FAIL\t"} {
		if seconds, ok := strings.CutPrefix(e.Output, prefix+e.Package+"\t"); ok && duration.MatchString(seconds) {
			return fresh
		}
	}
	return unknown
}

func (p *pending) add(e event) {
	if p.terminal != "" {
		p.invalid = true
	}
	if e.Test != "" {
		if p.summary != "" {
			p.invalid = true
		}
		if e.Action == "pass" || e.Action == "fail" {
			prev, seen := p.rows[e.Test]
			if seen {
				p.invalid = true
			}
			if prev.Action != "fail" {
				p.rows[e.Test] = e
			}
		}
		return
	}
	switch e.Action {
	case "output":
		if strings.HasPrefix(e.Output, "ok  \t") || strings.HasPrefix(e.Output, "FAIL\t") {
			if p.summary != "" {
				p.invalid = true
			}
			p.summary = summary(e)
			if strings.HasPrefix(e.Output, "FAIL\t") {
				p.expected = "fail"
			} else {
				p.expected = "pass"
			}
		}
	case "pass", "fail":
		p.terminal = e.Action
	}
}

func observe(transcript string, nativeStatus int) observation {
	result := observation{nativeStatus, make(map[string]outcome)}
	packages := make(map[string]*pending)
	lines := bufio.NewScanner(strings.NewReader(transcript))
	for lines.Scan() {
		var e event
		if json.Unmarshal(lines.Bytes(), &e) != nil || e.Package == "" {
			// A broken line leaves unfinished packages uncertain.
			for _, open := range packages {
				if open.terminal == "" {
					open.invalid = true
				}
			}
			continue
		}
		p := packages[e.Package]
		if p == nil {
			p = &pending{rows: make(map[string]event)}
			packages[e.Package] = p
		}
		p.add(e)
	}
	for pkg, p := range packages {
		source := p.summary
		if p.invalid || source == "" || p.terminal == "" || p.terminal != p.expected {
			source = unknown
		}
		for _, e := range p.rows {
			if e.Action == "fail" && p.terminal != "fail" {
				source = unknown
			}
		}
		for test, e := range p.rows {
			alias, ok := aliases[key{pkg, test}]
			if !ok {
				continue
			}
			row := outcome{action: e.Action, source: source}
			if source == fresh {
				row.freshSeconds = e.Elapsed
			}
			result.rows[alias] = row
		}
	}
	return result
}
