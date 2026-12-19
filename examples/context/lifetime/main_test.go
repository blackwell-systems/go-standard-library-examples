package main

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestTree(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, cancelA := context.WithCancel(parent)
	defer cancelA()
	b, cancelB := context.WithCancel(parent)
	defer cancelB()
	leaf, cancelLeaf := context.WithCancel(a)
	defer cancelLeaf()
	done := a.Done()
	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() { defer wg.Done(); cancelA() }()
	}
	wg.Wait()
	<-done
	<-leaf.Done()
	if a.Done() != done || a.Err() != context.Canceled ||
		leaf.Err() != context.Canceled || parent.Err() != nil || b.Err() != nil {
		t.Fatal("invalid child cancellation")
	}
	cancel()
	<-b.Done()
	late, cancelLate := context.WithCancel(parent)
	defer cancelLate()
	<-late.Done()
	if late.Err() != context.Canceled || b.Err() != context.Canceled {
		t.Fatal("invalid parent cancellation")
	}
}

func TestCancelBlockedSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	result := make(chan error, 1)
	go func() { result <- worker(ctx, out) }()
	if got := <-out; got != 0 {
		t.Fatal(got)
	}
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestCancelIsNotJoin(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cleanup := make(chan struct{})
	observed := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		close(observed)
		<-cleanup
	}()
	cancel()
	<-observed
	select {
	case <-done:
		t.Error("work completed before cleanup was permitted")
	default:
	}
	close(cleanup)
	<-done
}
