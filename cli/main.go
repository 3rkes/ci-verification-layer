package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// These wire types are local until issue #1 lands.
type request struct {
	Repo   string   `json:"repo"`
	Base   string   `json:"base_sha"`
	Head   string   `json:"head_sha"`
	Files  []string `json:"changed_files"`
	Runner string   `json:"runner"`
}
type decision struct {
	Argv    [][]string        `json:"argv,omitempty"`
	Full    bool              `json:"full_suite"`
	Tests   []string          `json:"tests,omitempty"`
	Reasons map[string]string `json:"skip_reasons,omitempty"`
}

var sha = regexp.MustCompile(`^([[:xdigit:]]{40}|[[:xdigit:]]{64})$`)
var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Conservative provisional subset of literal test IDs. Unrecognized syntax falls back.
var literalID = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./:-]*$`)

func bounded(r io.Reader) ([]byte, bool) {
	const limit = 1 << 20
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	return b, err == nil && len(b) <= limit && utf8.Valid(b)
}

// choose owns the one-shot CLI input. A blocked pipe read may outlive
// the deadline until process exit. Only main writes the final decision.
func choose(args []string, in io.Reader) decision {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	done := make(chan decision, 1)
	go func() { done <- chooseWithContext(ctx, args, in) }()

	select {
	case result := <-done:
		// Both cases may be ready, or the deadline timer may run late.
		if time.Now().Before(deadline) {
			return result
		}
	case <-ctx.Done():
	}
	return decision{Full: true}
}

func chooseWithContext(ctx context.Context, args []string, in io.Reader) decision {
	full := decision{Full: true}
	var q request
	f := flag.NewFlagSet("ci-select", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.StringVar(&q.Repo, "repo", "", "owner/name")
	f.StringVar(&q.Base, "base", "", "base commit")
	f.StringVar(&q.Head, "head", "", "head commit")
	f.StringVar(&q.Runner, "runner", "", "runner name")
	inventory := f.String("inventory", "", "complete local discovery JSON for runner formatting")
	endpoint := f.String("api", "", "selection endpoint")
	minimum := f.String("min-confidence", "", "required threshold")
	if f.Parse(args) != nil || f.NArg() != 0 {
		return full
	}
	threshold := exactConfidence(*minimum)
	if threshold == 0 {
		return full
	}
	seen := map[string]bool{}
	for _, arg := range args {
		// Flag values can be separate tokens. Valid values never begin with a dash.
		if strings.HasPrefix(arg, "-") {
			name, _, _ := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if seen[name] {
				return full
			}
			seen[name] = true
		}
	}
	u, err := url.Parse(*endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return full
	}
	if u.Scheme == "http" && !net.ParseIP(u.Hostname()).IsLoopback() {
		return full
	}
	if !repoName.MatchString(q.Repo) || !sha.MatchString(q.Base) || !sha.MatchString(q.Head) || len(q.Base) != len(q.Head) || strings.EqualFold(q.Base, q.Head) {
		return full
	}
	switch q.Runner {
	case "pytest", "jest", "vitest", "go":
	default:
		return full
	}
	diff, ok := bounded(in)
	if ctx.Err() != nil || !ok || len(diff) == 0 || diff[len(diff)-1] != 0 {
		return full
	}
	q.Files = strings.Split(string(diff[:len(diff)-1]), "\x00")
	for _, path := range q.Files {
		for _, part := range strings.Split(path, "/") {
			if part == "" || part == "." || part == ".." {
				return full
			}
		}
	}
	payload, err := json.Marshal(q)
	if err != nil {
		return full
	}
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), bytes.NewReader(payload))
	if err != nil {
		return full
	}
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	// Validation and marshaling can consume the remaining budget before
	// the context timer delivers cancellation.
	deadline, limited := ctx.Deadline()
	if ctx.Err() != nil || (limited && !time.Now().Before(deadline)) {
		return full
	}
	resp, err := client.Do(req)
	if err != nil {
		return full
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(resp.Header.Values("Content-Range")) != 0 {
		return full
	}
	body, ok := bounded(resp.Body)
	if !ok {
		return full
	}
	result := parse(body, threshold)
	if seen["inventory"] && !result.Full {
		result = formatInventory(q.Runner, *inventory, result)
	}
	if ctx.Err() != nil {
		return full
	}
	return result
}

// Bound both the input and the exponent before constructing a rational.
var decimalConfidence = regexp.MustCompile(`^[+]?([0-9]+([.][0-9]*)?|[.][0-9]+)([eE][+-]?[0-9]{1,3})?$`)

// Only support decimals that survive the CLI's float64 text round trip.
// Distinct accepted decimals therefore cannot compare equal after conversion.
func exactConfidence(raw string) float64 {
	if len(raw) > 64 || !decimalConfidence.MatchString(raw) {
		return 0
	}
	value, ok := new(big.Rat).SetString(raw)
	if !ok || value.Sign() <= 0 || value.Cmp(big.NewRat(1, 1)) > 0 {
		return 0
	}
	f, _ := value.Float64()
	back, ok := new(big.Rat).SetString(strconv.FormatFloat(f, 'g', -1, 64))
	if !ok || value.Cmp(back) != 0 {
		return 0
	}
	return f
}

// Read exact field names once. Struct unmarshalling alone accepts duplicates
// and case-insensitive aliases.
func parse(body []byte, threshold float64) decision {
	full := decision{Full: true}
	d := json.NewDecoder(bytes.NewReader(body))
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return full
	}
	var reasons map[string]string
	var tests []string
	var confidence json.RawMessage
	var flag *bool
	seen := map[string]bool{}
	for d.More() {
		tok, err = d.Token()
		name, ok := tok.(string)
		if err != nil || !ok || seen[name] {
			return full
		}
		seen[name] = true
		switch name {
		case "skip_reasons":
			reasons = readReasons(d)
			if reasons == nil {
				return full
			}
		case "tests":
			err = d.Decode(&tests)
		case "full_suite":
			err = d.Decode(&flag)
		case "confidence":
			err = d.Decode(&confidence)
		default:
			return full
		}
		if err != nil {
			return full
		}
	}
	tok, err = d.Token()
	if err != nil || tok != json.Delim('}') {
		return full
	}
	if _, err = d.Token(); err != io.EOF || flag == nil || *flag || len(tests) == 0 || len(reasons) == 0 {
		return full
	}
	score := exactConfidence(string(confidence))
	if !(0 < threshold && threshold <= score) {
		return full
	}
	sort.Strings(tests)
	for i, id := range tests {
		if !validID(id) || reasons[id] != "" || (i > 0 && tests[i-1] == id) {
			return full
		}
	}
	return decision{Tests: tests, Reasons: reasons}
}

func validID(id string) bool { return literalID.MatchString(id) && !strings.Contains(id, "..") }

func readReasons(d *json.Decoder) map[string]string {
	tok, err := d.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	reasons := make(map[string]string)
	for d.More() {
		key, err := d.Token()
		id, ok := key.(string)
		if err != nil || !ok || !validID(id) || reasons[id] != "" {
			return nil
		}
		var reason string
		if d.Decode(&reason) != nil || strings.TrimSpace(reason) == "" || strings.IndexFunc(reason, unicode.IsControl) >= 0 || strings.ContainsRune(reason, utf8.RuneError) {
			return nil
		}
		reasons[id] = reason
	}
	end, err := d.Token()
	if err != nil || end != json.Delim('}') {
		return nil
	}
	return reasons
}

func main() {
	if json.NewEncoder(os.Stdout).Encode(choose(os.Args[1:], os.Stdin)) != nil {
		os.Exit(1)
	}
}
