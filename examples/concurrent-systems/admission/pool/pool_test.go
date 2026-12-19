package pool

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

// signalContext reports the first call of Done, which Submit makes
// after it has found the queue full.
type signalContext struct {
	context.Context
	once    sync.Once
	waiting chan struct{}
}

func (c *signalContext) Done() <-chan struct{} {
	c.once.Do(func() { close(c.waiting) })
	return c.Context.Done()
}

func newSignalContext(ctx context.Context) *signalContext {
	return &signalContext{Context: ctx, waiting: make(chan struct{})}
}

func canceledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestSaturatedAdmission(t *testing.T) {
	p := New(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(func() { unblock(); p.Shutdown(canceledContext()) })
	var completed atomic.Int32
	count := func(context.Context) { completed.Add(1) }
	if err := p.TrySubmit(func(context.Context) {
		close(started)
		<-release
		completed.Add(1)
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := p.TrySubmit(count); err != nil {
		t.Fatal(err)
	}
	if err := p.TrySubmit(count); err != ErrFull {
		t.Fatalf("full = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	first := newSignalContext(ctx)
	result := make(chan error, 1)
	go func() { result <- p.Submit(first, count) }()
	<-first.waiting
	cancel()
	if err := <-result; err != context.Canceled {
		t.Fatalf("waiting cancel = %v", err)
	}
	// Another waiting caller must be woken by real capacity.
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	second := newSignalContext(ctx2)
	go func() { result <- p.Submit(second, count) }()
	<-second.waiting
	unblock()
	if err := <-result; err != nil {
		t.Fatalf("admit after capacity = %v", err)
	}
	if !p.Shutdown(context.Background()) {
		t.Fatal("drain reported a canceled context")
	}
	if got := completed.Load(); got != 3 {
		t.Fatalf("completed = %d", got)
	}
	if err := p.TrySubmit(count); err != ErrClosed {
		t.Fatalf("after shutdown = %v", err)
	}
}

func TestStopWakesWaiterAndDrainJoins(t *testing.T) {
	p := New(1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(func() { unblock(); p.Shutdown(canceledContext()) })
	var completed atomic.Int32
	if err := p.TrySubmit(func(context.Context) {
		close(started)
		<-release
		completed.Add(1)
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := p.TrySubmit(func(context.Context) {
		completed.Add(1)
	}); err != nil {
		t.Fatal(err)
	}
	ctx := newSignalContext(context.Background())
	result := make(chan error, 1)
	go func() { result <- p.Submit(ctx, func(context.Context) {}) }()
	<-ctx.waiting
	p.Stop()
	if err := <-result; err != ErrClosed {
		t.Fatalf("closed waiter = %v", err)
	}
	if got := completed.Load(); got != 0 {
		t.Fatalf("completion before release = %d", got)
	}
	unblock()
	p.Shutdown(context.Background())
	if got := completed.Load(); got != 2 {
		t.Fatalf("drained = %d", got)
	}
}

func TestCancelAndJoin(t *testing.T) {
	p := New(1, 1)
	t.Cleanup(func() { p.Shutdown(canceledContext()) })
	started, cleaned := make(chan struct{}), make(chan struct{})
	if err := p.TrySubmit(func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(cleaned)
	}); err != nil {
		t.Fatal(err)
	}
	<-started
	var queuedCanceled atomic.Bool
	if err := p.TrySubmit(func(ctx context.Context) {
		queuedCanceled.Store(ctx.Err() == context.Canceled)
	}); err != nil {
		t.Fatal(err)
	}
	if p.Shutdown(canceledContext()) {
		t.Fatal("shutdown reported completion in time")
	}
	select {
	case <-cleaned:
	default:
		t.Fatal("cleanup not joined")
	}
	if !queuedCanceled.Load() {
		t.Fatal("accepted queued work did not observe canceled context")
	}
}

// tag::refuse-waiter[]
func TestStopRefusesWaitingCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := New(1, 1)
		gate := make(chan struct{})
		defer p.Shutdown(t.Context())
		defer close(gate) // runs before Shutdown
		hold := func(context.Context) { <-gate }
		for range 2 { // one task active, one queued
			if err := p.Submit(t.Context(), hold); err != nil {
				t.Fatal(err)
			}
		}
		var err error
		returned := false
		go func() {
			err = p.Submit(t.Context(), hold)
			returned = true
		}()
		synctest.Wait()
		if returned {
			t.Fatalf("Submit did not wait: %v", err)
		}
		p.Stop()
		synctest.Wait()
		if !returned || !errors.Is(err, ErrClosed) {
			t.Errorf("returned = %t, err = %v", returned, err)
		}
	})
}

// end::refuse-waiter[]
