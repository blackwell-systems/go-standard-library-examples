package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCircularWaitEscapes(t *testing.T) {
	a, b := newResource(), newResource()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var held sync.WaitGroup
	held.Add(2)
	one, two := make(chan error, 1), make(chan error, 1)
	go func() { one <- takeBoth(ctx, a, b, &held) }()
	go func() { two <- takeBoth(context.Background(), b, a, &held) }()
	held.Wait()
	if len(a.token) != 0 || len(b.token) != 0 {
		t.Fatal("both first resources must remain held")
	}
	cancel()
	if err := <-one; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled task = %v", err)
	}
	if err := <-two; err != nil {
		t.Fatalf("remaining task = %v", err)
	}
	if len(a.token) != 1 || len(b.token) != 1 {
		t.Fatal("resources not restored")
	}
}

func TestConsistentOrder(t *testing.T) {
	a, b := newResource(), newResource()
	var active, complete atomic.Int32
	var overlap atomic.Bool
	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			errs <- ordered(context.Background(), a, b, func() {
				if active.Add(1) != 1 {
					overlap.Store(true)
				}
				complete.Add(1)
				active.Add(-1)
			})
		}()
	}
	close(start)
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if complete.Load() != 2 || overlap.Load() ||
		len(a.token) != 1 || len(b.token) != 1 {
		t.Fatal("exclusive work or resource restoration failed")
	}
}

func send(ctx context.Context, out chan<- int, value int) error {
	select {
	case out <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestAbandonedReceiver(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := make(chan int)
	entered := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		close(entered)
		result <- send(ctx, out, 7)
	}()
	<-entered
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("send = %v", err)
	}
}
