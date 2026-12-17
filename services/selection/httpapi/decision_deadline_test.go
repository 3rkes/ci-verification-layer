package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type decisionBudgetBody struct {
	io.Reader
	firstRead time.Time
}

func (b *decisionBudgetBody) Read(p []byte) (int, error) {
	if b.firstRead.IsZero() {
		b.firstRead = time.Now()
	}
	return b.Reader.Read(p)
}

func TestDecisionBudgetStartsBeforeRead(t *testing.T) {
	for _, name := range []string{"handler budget", "earlier caller deadline"} {
		t.Run(name, func(t *testing.T) {
			body := &decisionBudgetBody{Reader: strings.NewReader(fixture(t, "request"))}
			want := positive(t)
			reply := positive(t)
			type observation struct {
				ctx      context.Context
				deadline time.Time
			}
			observed := make(chan observation, 1)
			h := NewHandler(func(ctx context.Context, _ Request) (Decision, *float64, error) {
				deadline, _ := ctx.Deadline()
				observed <- observation{ctx, deadline}
				cutoff := 0.8
				return reply, &cutoff, nil
			})

			parent := context.Background()
			var earlier time.Time
			if name == "earlier caller deadline" {
				earlier = time.Now().Add(2 * time.Second)
				var cancel context.CancelFunc
				parent, cancel = context.WithDeadline(parent, earlier)
				defer cancel()
			}
			req := httptest.NewRequest(http.MethodPost, "/", body).WithContext(parent)
			rec := httptest.NewRecorder()
			start := time.Now()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			var got Decision
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("bound subset = %+v, want %+v", got, want)
			}

			select {
			case obs := <-observed:
				if earlier.IsZero() {
					lo, hi := start.Add(3*time.Second), body.firstRead.Add(3*time.Second)
					if obs.deadline.Before(lo) || obs.deadline.After(hi) {
						t.Fatalf("deadline %v outside [%v, %v]", obs.deadline, lo, hi)
					}
				} else if !obs.deadline.Equal(earlier) {
					t.Fatalf("deadline = %v, want caller deadline %v", obs.deadline, earlier)
				}
				if err := obs.ctx.Err(); err != context.Canceled {
					t.Fatalf("selector context after return = %v, want canceled", err)
				}
			default:
				t.Fatal("handler returned without calling selector")
			}
		})
	}
}
