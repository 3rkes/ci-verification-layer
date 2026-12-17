// Command wasteexportpresentation renders a Markdown index for a synthetic local export.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type report struct {
	Capture      string
	Scope        string
	History      string
	ObservedJobs *int
}

// parseReport accepts one flat object with exactly one of each fixture field.
func parseReport(data []byte) (report, error) {
	var r report
	invalid := errors.New("invalid machine-readable report")
	// Validate the entire document, including the closing brace and trailing input.
	if !json.Valid(data) {
		return report{}, invalid
	}
	d := json.NewDecoder(bytes.NewReader(data))
	if start, err := d.Token(); err != nil || start != json.Delim('{') {
		return report{}, invalid
	}
	remaining := map[string]any{
		"capture": &r.Capture, "scope": &r.Scope,
		"history": &r.History, "observed_jobs": &r.ObservedJobs,
	}
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		target, allowed := remaining[name]
		if err != nil || !ok || !allowed || d.Decode(target) != nil {
			return report{}, invalid
		}
		delete(remaining, name)
	}
	if len(remaining) != 0 {
		return report{}, invalid
	}
	return r, nil
}

func renderIndex(args []string, out io.Writer) error {
	if len(args) != 3 || args[1] == "" || args[2] == "" {
		return errors.New("usage: wasteexportpresentation DIRECTORY EXPECTED_CAPTURE EXPECTED_SCOPE")
	}
	dir, capture, scope := args[0], args[1], args[2]
	const lineBreaks = "\r\n\v\f\u0085\u2028\u2029"
	if strings.ContainsAny(capture, lineBreaks) || strings.ContainsAny(scope, lineBreaks) {
		return errors.New("capture and scope must each fit on one line")
	}
	data, err := os.ReadFile(filepath.Join(dir, "report.json"))
	if err != nil {
		return errors.New("machine-readable report unavailable")
	}
	r, err := parseReport(data)
	if err != nil || r.Capture != capture || r.Scope != scope ||
		r.ObservedJobs == nil || *r.ObservedJobs < 0 {
		return errors.New("machine-readable report incomplete or outside requested export")
	}
	switch r.History {
	case "complete", "partial", "unknown":
	default:
		return errors.New("missing or invalid history status")
	}
	// The text fixture carries its own identity and evidence. Require the whole
	// rendering, including the last line, before exposing either link.
	want := fmt.Sprintf("Capture: %s\nScope: %s\nHistory: %s\nObserved jobs: %d\n",
		capture, scope, r.History, *r.ObservedJobs)
	body, err := os.ReadFile(filepath.Join(dir, "report.txt"))
	if err != nil || string(body) != want {
		return errors.New("text report unavailable, incomplete or inconsistent with requested export")
	}
	_, err = fmt.Fprintf(out, "# Local waste report\n\n"+
		"[Text summary](report.txt) gives the observed job count for the requested capture and scope.\n\n"+
		"[Machine-readable report](report.json) exposes the same count and identifiers as JSON.\n\n"+
		"Reported history coverage: %s. The links identify the export pair. History completeness requires separate evidence.\n", r.History)
	return err
}

func main() {
	if err := renderIndex(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
