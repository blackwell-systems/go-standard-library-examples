package main

import (
	"context"
	"errors"
	"sync"
	"testing"
)

// The first Unlock is Wait releasing the predicate lock. Hold it
// at this boundary until the test requests cancellation.
type gatedLocker struct {
	sync.Mutex
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (l *gatedLocker) Unlock() {
	l.once.Do(func() {
		close(l.entered)
		<-l.release
	})
	l.Mutex.Unlock()
}

func TestConditionCancellationAtWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l := &gatedLocker{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	c := sync.NewCond(l)
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- waitReady(ctx, c, func() bool { return false })
	}()
	<-l.entered
	cancel()
	close(l.release)
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	<-done
}

func TestConditionReady(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := sync.NewCond(&sync.Mutex{})
	if err := waitReady(ctx, c, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	cancel()
	<-ctx.Done()
	// This helper chooses readiness when both are present.
	if err := waitReady(ctx, c, func() bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := waitReady(ctx, c, func() bool { return false }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestConditionSignal(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l := &gatedLocker{
		entered: make(chan struct{}),
		release: make(chan struct{}),
	}
	c := sync.NewCond(l)
	ready := false
	result := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		defer close(done)
		result <- waitReady(ctx, c, func() bool { return ready })
	}()
	<-l.entered
	close(l.release)
	l.Lock()
	ready = true
	c.Signal()
	l.Unlock()
	if err := <-result; err != nil {
		t.Error(err)
	}
	<-done
}
