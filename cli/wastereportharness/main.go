package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"
)

type window struct {
	Start time.Time `json:"start_inclusive"`
	End   time.Time `json:"end_exclusive"`
}

func fixedWindow() window {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	return window{start, start.AddDate(0, 0, 30)}
}

type evidence struct {
	fullWindow bool
	minutes    *int
}
type reader interface {
	Read(context.Context, window) (evidence, error)
}
type renderer interface {
	Render(io.Writer, window, evidence) error
}

type fixtureReader struct {
	name string
	diag io.Writer
}

func (f fixtureReader) Read(ctx context.Context, w window) (evidence, error) {
	if err := ctx.Err(); err != nil {
		return evidence{}, err
	}
	if w != fixedWindow() {
		return evidence{}, fmt.Errorf("unknown window")
	}
	minutes := 0
	switch f.name {
	case "positive":
		minutes = 42
	case "zero":
	case "missing":
		return evidence{}, nil
	case "partial":
		minutes = 7
		return evidence{false, &minutes}, nil
	case "wait":
		fmt.Fprintln(f.diag, "synthetic: waiting")
		<-ctx.Done()
		return evidence{}, ctx.Err()
	default:
		return evidence{}, fmt.Errorf("unknown fixture")
	}
	return evidence{true, &minutes}, nil
}

type jsonRenderer struct{}

func (jsonRenderer) Render(out io.Writer, w window, e evidence) error {
	report := struct {
		Synthetic bool   `json:"synthetic"`
		Window    window `json:"window"`
		Status    string `json:"status"`
		Minutes   *int   `json:"ci_minutes"`
	}{true, w, "unverified", nil}
	if e.fullWindow && e.minutes != nil && *e.minutes >= 0 {
		report.Status = "complete"
		report.Minutes = e.minutes
	}
	return json.NewEncoder(out).Encode(report)
}

func run(ctx context.Context, r reader, render renderer, out, diag io.Writer) int {
	w := fixedWindow()
	e, err := r.Read(ctx, w)
	if ctx.Err() != nil {
		fmt.Fprintln(diag, "synthetic: canceled")
		return 1
	}
	if err != nil {
		fmt.Fprintln(diag, "synthetic: read failed")
		return 1
	}
	if render.Render(out, w, e) != nil {
		fmt.Fprintln(diag, "synthetic: output failed")
		return 1
	}
	return 0
}

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "positive", "zero", "partial", "missing", "wait":
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
			code := run(ctx, fixtureReader{os.Args[1], os.Stderr}, jsonRenderer{}, os.Stdout, os.Stderr)
			stop()
			os.Exit(code)
		}
	}
	fmt.Fprintln(os.Stderr, "synthetic: invalid fixture")
	os.Exit(2)
}
