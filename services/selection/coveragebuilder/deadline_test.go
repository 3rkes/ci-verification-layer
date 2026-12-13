package coveragebuilder

import (
	"bytes"
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
)

// prefixReader returns canonical bytes once, then blocks until Close interrupts it.
type prefixReader struct {
	prefix      []byte
	ctx         context.Context
	consumed    int
	liveAtStall bool
	closed      chan struct{}
}

func (p *prefixReader) Read(b []byte) (int, error) {
	if p.consumed == 0 {
		p.consumed = copy(b, p.prefix)
		return p.consumed, nil
	}
	p.liveAtStall = p.ctx.Err() == nil
	<-p.closed
	return 0, errors.New("closed during read")
}
func (p *prefixReader) Close() error { close(p.closed); return nil }

func TestReadDeadlineAfterPrefix(t *testing.T) {
	l, run, events := localFixture(t)
	mem := memoryStore{}
	ref, err := Build(context.Background(), mem, run, events)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	p := &prefixReader{prefix: bytes.Clone(mem[ref][:17]), ctx: ctx, closed: make(chan struct{})}
	done := make(chan LocalResult, 1)
	go func() {
		done <- l.read(ctx, Measurement{ref, time.Now()}, run, time.Hour, localBytes, func(Reference, int) (io.ReadCloser, error) { return p, nil })
	}()
	select {
	case got := <-done:
		if !reflect.DeepEqual(got, LocalResult{FullSuite: true}) || p.consumed != 17 || !p.liveAtStall || ctx.Err() != context.DeadlineExceeded {
			t.Fatalf("fallback=%+v bytes=%d live=%v err=%v", got, p.consumed, p.liveAtStall, ctx.Err())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("deadline failed to interrupt prefix read")
	}
}
