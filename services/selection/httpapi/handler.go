package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"
)

const bodyLimit = 1 << 20
const defaultTimeout = 3 * time.Second

// Selector returns an immutable decision and the applicable repository cutoff.
// Implementations honor ctx and persist skip reasons before returning a subset.
type Selector func(context.Context, Request) (Decision, *float64, error)
type handler struct {
	selectTests Selector
	timeout     time.Duration
}

func NewHandler(selector Selector) http.Handler { return handler{selector, defaultTimeout} }

func fallback(w http.ResponseWriter, b Binding, reason string) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		http.Error(w, "run full suite", http.StatusServiceUnavailable)
		return
	}
	write(w, Decision{Binding: b, Kind: "response", DecisionID: hex.EncodeToString(token[:]), FullSuite: true, FallbackReason: reason, Selected: []Selection{}, Skipped: []Skip{}})
}
func write(w http.ResponseWriter, d Decision) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(d)
}

type result struct {
	d      Decision
	cutoff *float64
	err    error
}

// net/http cannot recover a panic on the selector goroutine.
func invoke(ctx context.Context, selector Selector, req Request) (out result) {
	defer func() {
		if recover() != nil {
			out = result{err: errors.New("selector failed")}
		}
	}()
	out.d, out.cutoff, out.err = selector(ctx, req)
	return out
}

func (h handler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), h.timeout)
	defer cancel()
	if req.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "run full suite", http.StatusMethodNotAllowed)
		return
	}
	stop := context.AfterFunc(ctx, func() { req.Body.Close() })
	defer stop()
	raw, err := io.ReadAll(http.MaxBytesReader(w, req.Body, bodyLimit))
	if err != nil {
		http.Error(w, "run full suite", http.StatusBadRequest)
		return
	}
	r, ok := decode(raw)
	if !r.Binding.valid() {
		http.Error(w, "run full suite", http.StatusBadRequest)
		return
	}
	if ctx.Err() != nil {
		fallback(w, r.Binding, "timeout")
		return
	}
	if !ok {
		fallback(w, r.Binding, "invalid_data")
		return
	}
	if h.selectTests == nil {
		fallback(w, r.Binding, "error")
		return
	}
	done := make(chan result, 1)
	input := r
	input.Inventory = slices.Clone(r.Inventory)
	go func() {
		done <- invoke(ctx, h.selectTests, input)
	}()
	select {
	case <-ctx.Done():
		fallback(w, r.Binding, "timeout")
	case res := <-done:
		reason := ""
		switch {
		case res.err != nil:
			reason = "error"
		case !res.d.valid(r, res.cutoff):
			reason = "invalid_data"
		}
		if ctx.Err() != nil {
			reason = "timeout"
		}
		if reason != "" {
			fallback(w, r.Binding, reason)
			return
		}
		write(w, res.d)
	}
}
