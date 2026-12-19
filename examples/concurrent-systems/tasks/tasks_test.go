package main

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestCollectAll(t *testing.T) {
	second := make(chan struct{})
	var finished atomic.Int32
	got := collectAll(context.Background(), []task{
		func(context.Context) error {
			<-second
			finished.Add(1)
			return errPrice
		},
		func(context.Context) error {
			defer close(second)
			finished.Add(1)
			return errStock
		},
		func(context.Context) error {
			finished.Add(1)
			return nil
		},
	})
	if len(got) != 3 || got[0] != errPrice || got[1] != errStock ||
		got[2] != nil || finished.Load() != 3 {
		t.Fatalf("slots = %v, finished = %d", got, finished.Load())
	}
	joined := errors.Join(got...)
	if !errors.Is(joined, errPrice) || !errors.Is(joined, errStock) {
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
				return errPrice
			},
			func(ctx context.Context) error {
				close(started)
				<-ctx.Done()
				observed <- context.Cause(ctx)
				<-release
				close(cleaned)
				return errAudit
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
	if cause := <-observed; cause != errPrice {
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
	if got != errPrice || errors.Is(got, errAudit) {
		t.Fatalf("returned cause = %v", got)
	}
}

func TestParentCause(t *testing.T) {
	parent, cancel := context.WithCancelCause(context.Background())
	cancel(errStock)
	var calls atomic.Int32
	got := failFast(parent, []task{func(context.Context) error {
		calls.Add(1)
		return errPrice
	}})
	if got != errStock || calls.Load() != 0 {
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
