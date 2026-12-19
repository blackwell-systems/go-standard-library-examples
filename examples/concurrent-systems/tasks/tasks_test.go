package tasks

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

type task func(context.Context) error

// tag::collect-all[]
func collectAll(ctx context.Context, tasks []task) []error {
	results := make([]error, len(tasks))
	var wg sync.WaitGroup
	for i, run := range tasks {
		wg.Go(func() {
			results[i] = run(ctx)
		})
	}
	wg.Wait()
	return results
}

// end::collect-all[]

// tag::fail-fast[]
func failFast(parent context.Context, tasks []task) error {
	ctx, cancel := context.WithCancelCause(parent)
	defer cancel(nil)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	var wg sync.WaitGroup
	for _, run := range tasks {
		wg.Go(func() {
			if err := run(ctx); err != nil {
				cancel(err)
			}
		})
	}
	wg.Wait()
	return context.Cause(ctx)
}

// end::fail-fast[]

var (
	errFirst   = errors.New("first task failed")
	errSecond  = errors.New("second task failed")
	errCleanup = errors.New("peer cleanup failed")
)

func TestCollectAll(t *testing.T) {
	second := make(chan struct{})
	var finished atomic.Int32
	got := collectAll(context.Background(), []task{
		func(context.Context) error {
			<-second
			finished.Add(1)
			return errFirst
		},
		func(context.Context) error {
			defer close(second)
			finished.Add(1)
			return errSecond
		},
		func(context.Context) error {
			finished.Add(1)
			return nil
		},
	})
	if len(got) != 3 || got[0] != errFirst || got[1] != errSecond ||
		got[2] != nil || finished.Load() != 3 {
		t.Fatalf("slots = %v, finished = %d", got, finished.Load())
	}
	joined := errors.Join(got...)
	if !errors.Is(joined, errFirst) || !errors.Is(joined, errSecond) {
		t.Fatalf("joined = %v", joined)
	}
}

func TestFailFastWaitsForCleanup(t *testing.T) {
	started := make(chan struct{})
	observed := make(chan error, 1)
	release := make(chan struct{})
	cleaned := make(chan struct{})
	done := make(chan struct{})
	var got error
	go func() {
		defer close(done)
		got = failFast(context.Background(), []task{
			func(context.Context) error {
				<-started
				return errFirst
			},
			func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				observed <- context.Cause(ctx)
				<-release
				close(cleaned)
				return errCleanup
			},
		})
	}()
	var released bool
	defer func() {
		if !released {
			close(release)
		}
		<-done
	}()
	if cause := <-observed; cause != errFirst {
		t.Fatalf("peer cause = %v", cause)
	}
	select {
	case <-done:
		t.Error("returned before cleanup release")
	default:
	}
	close(release)
	released = true
	<-done
	select {
	case <-cleaned:
	default:
		t.Fatal("cleanup not observed before return")
	}
	if got != errFirst || errors.Is(got, errCleanup) {
		t.Fatalf("returned cause = %v", got)
	}
}

func TestParentCause(t *testing.T) {
	parent, cancel := context.WithCancelCause(context.Background())
	cancel(errSecond)
	var calls atomic.Int32
	got := failFast(parent, []task{func(context.Context) error {
		calls.Add(1)
		return errFirst
	}})
	if got != errSecond || calls.Load() != 0 {
		t.Fatalf("cause = %v, calls = %d", got, calls.Load())
	}
}

func TestSuccess(t *testing.T) {
	ok := func(context.Context) error { return nil }
	if err := failFast(context.Background(), []task{ok, ok}); err != nil {
		t.Fatal(err)
	}
	if err := failFast(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if got := collectAll(context.Background(), nil); len(got) != 0 {
		t.Fatal(got)
	}
}
