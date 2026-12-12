package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, e := os.ReadFile("../../../api/examples/" + name + ".json")
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func positive(t *testing.T) Decision {
	t.Helper()
	var d Decision
	if e := json.Unmarshal([]byte(fixture(t, "selection")), &d); e != nil {
		t.Fatal(e)
	}
	return d
}
func call(t *testing.T, h handler, ctx context.Context, body string) (int, Decision) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/", strings.NewReader(body)).WithContext(ctx))
	var d Decision
	if rec.Code == 200 {
		if e := json.Unmarshal(rec.Body.Bytes(), &d); e != nil {
			t.Fatal(e)
		}
	}
	return rec.Code, d
}
func expectFull(t *testing.T, d Decision, b Binding, reason string) {
	t.Helper()
	if d.Binding != b || !d.FullSuite || d.FallbackReason != reason || !d.valid(Request{Binding: b}, nil) {
		t.Fatalf("unexpected fallback %+v", d)
	}
}
func TestDecisions(t *testing.T) {
	body := fixture(t, "request")
	ctx := context.Background()
	for name, edit := range map[string]func(*Decision){
		"valid": func(*Decision) {}, "version": func(d *Decision) { d.Version = "selection.v2" },
		"repo": func(d *Decision) { d.Repo += "2" }, "base": func(d *Decision) { d.BaseSHA = d.HeadSHA }, "head": func(d *Decision) { d.HeadSHA = d.BaseSHA }, "runner": func(d *Decision) { d.Runner = "go" }, "inventory": func(d *Decision) { d.InventoryID += "2" },
		"unknown": func(d *Decision) { d.Selected[0].TestID = "unknown" }, "kind": func(d *Decision) { d.Selected[0].Kind = "go_test" }, "empty": func(d *Decision) { d.Selected = []Selection{} }, "partial": func(d *Decision) { d.Skipped = []Skip{} }, "overlap": func(d *Decision) { d.Skipped[0].TestID = d.Selected[0].TestID }, "reason": func(d *Decision) { d.Skipped[0].Reason = Reason{} }, "score": func(d *Decision) { d.Skipped[0].Reason.Rule = "model_score" }, "low confidence": func(d *Decision) { v := 0.1; d.Confidence = &v },
	} {
		t.Run(name, func(t *testing.T) {
			d := positive(t)
			binding := d.Binding
			edit(&d)
			cutoff := 0.8
			sel := func(context.Context, Request) (Decision, *float64, error) { return d, &cutoff, nil }
			code, got := call(t, NewHandler(sel).(handler), ctx, body)
			if code != 200 {
				t.Fatal(code)
			}
			if name == "valid" {
				if got.FullSuite || got.DecisionID != d.DecisionID || !got.valid(Request{Binding: binding, Inventory: []string{d.Selected[0].TestID, d.Skipped[0].TestID}}, &cutoff) {
					t.Fatal(got)
				}
				return
			}
			expectFull(t, got, binding, "invalid_data")
		})
	}
}
func TestDecode(t *testing.T) {
	body := fixture(t, "request")
	binding := positive(t).Binding
	for _, s := range []string{"{", body + "{}", body + strings.Repeat(" ", bodyLimit), strings.Replace(body, "selection.v1", "selection.v2", 1), strings.Replace(body, binding.HeadSHA, "short", 1), strings.Replace(body, "\"repo\":", "\"repo\":\"other\",\"repo\":", 1)} {
		code, _ := call(t, handler{nil, defaultTimeout}, context.Background(), s)
		if code != 400 {
			t.Fatal(code)
		}
	}
	for _, s := range []string{strings.Replace(body, "renamed", "modified", 1), strings.Replace(body, "src/cart.py", "../cart.py", 1), strings.Replace(body, "changed_files", "Changed_Files", 1), strings.Replace(body, "tests/test_user.py::test_login", "tests/test_cart.py::test_add", 1), strings.Replace(body, "\"kind\":", "\"extra\":true,\"kind\":", 1)} {
		code, d := call(t, handler{nil, defaultTimeout}, context.Background(), s)
		if code != 200 {
			t.Fatal(code)
		}
		expectFull(t, d, binding, "invalid_data")
	}
}
func TestCancellationAndErrors(t *testing.T) {
	body := fixture(t, "request")
	d := positive(t)
	cutoff := 0.8
	if NewHandler(nil).(handler).timeout != 3*time.Second {
		t.Fatal("default deadline")
	}
	release := make(chan struct{})
	defer close(release)
	for _, name := range []string{"timeout", "cancel", "error", "missing cutoff"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			sel := func(context.Context, Request) (Decision, *float64, error) {
				switch name {
				case "timeout":
					<-release
				case "cancel":
					cancel()
				case "error":
					return d, &cutoff, errors.New("fixture")
				case "missing cutoff":
					return d, nil, nil
				}
				return d, &cutoff, nil
			}
			timeout := defaultTimeout
			if name == "timeout" {
				timeout = 10 * time.Millisecond
			}
			_, got := call(t, handler{sel, timeout}, ctx, body)
			reason := "timeout"
			if name == "error" {
				reason = "error"
			}
			if name == "missing cutoff" {
				reason = "invalid_data"
			}
			expectFull(t, got, d.Binding, reason)
		})
	}
}

func TestExplicitFullSuite(t *testing.T) {
	var want Decision
	if err := json.Unmarshal([]byte(fixture(t, "full-suite")), &want); err != nil {
		t.Fatal(err)
	}
	sel := func(context.Context, Request) (Decision, *float64, error) { return want, nil, nil }
	code, got := call(t, handler{sel, defaultTimeout}, context.Background(), fixture(t, "request"))
	if code != 200 || got.DecisionID != want.DecisionID {
		t.Fatalf("status %d, decision %+v", code, got)
	}
	expectFull(t, got, want.Binding, want.FallbackReason)
}

func TestDeadlineDuringRead(t *testing.T) {
	reader, writer := io.Pipe()
	defer writer.Close()
	req := httptest.NewRequest("POST", "/", reader)
	rec := httptest.NewRecorder()
	handler{nil, 10 * time.Millisecond}.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("incomplete input returned %d", rec.Code)
	}
}
