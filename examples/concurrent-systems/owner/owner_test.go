package main

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestConcurrentReservations(t *testing.T) {
	o := newOwner(1, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	var wg sync.WaitGroup
	responses := make(chan reply, 2)
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := o.call(context.Background(), reserve, 1)
			responses <- r
			errs <- err
		}()
	}
	wg.Wait()
	accepted := 0
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
		r := <-responses
		if r.available < 0 || r.reserved < 0 || r.available+r.reserved != 1 {
			t.Fatalf("invalid snapshot: %+v", r)
		}
		if r.accepted {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatalf("accepted = %d", accepted)
	}
	r, err := o.call(context.Background(), release, 1)
	if err != nil || !r.accepted || r.state != (state{1, 0}) {
		t.Fatalf("release = %+v, %v", r, err)
	}
}

func TestCancellationAfterAdmission(t *testing.T) {
	entered, unblock := make(chan struct{}), make(chan struct{})
	var enteredOnce, releaseOnce sync.Once
	open := func() { releaseOnce.Do(func() { close(unblock) }) }
	o := newOwner(1, func() {
		enteredOnce.Do(func() { close(entered) })
		<-unblock
	})
	t.Cleanup(func() { open(); _ = o.shutdown() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type outcome struct {
		reply
		err error
	}
	result := make(chan outcome, 1)
	go func() {
		r, err := o.call(ctx, reserve, 1)
		result <- outcome{r, err}
	}()
	<-entered // owner applied the accepted operation before replying
	cancel()
	select {
	case <-result:
		t.Fatal("returned before reply gate")
	default:
	}
	open()
	got := <-result
	if got.err != nil || !got.accepted || got.state != (state{0, 1}) {
		t.Fatalf("admitted operation = %+v", got)
	}
}

func TestAdmissionCancellationAndShutdown(t *testing.T) {
	o := newOwner(3, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := o.call(ctx, reserve, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled admission = %v", err)
	}
	r, err := o.call(context.Background(), snapshot, 0)
	if err != nil || r.state != (state{3, 0}) {
		t.Fatalf("snapshot = %+v, %v", r, err)
	}
	if err := o.shutdown(); err != nil {
		t.Fatal(err)
	}
	if _, err := o.call(context.Background(), reserve, 1); !errors.Is(err, errClosed) {
		t.Fatalf("after shutdown = %v", err)
	}
	if err := o.shutdown(); err != nil {
		t.Fatal(err)
	}
}

func TestRefusedTransition(t *testing.T) {
	o := newOwner(2, nil)
	t.Cleanup(func() { _ = o.shutdown() })
	for _, n := range []int64{-1, 0, 3} {
		r, err := o.call(context.Background(), reserve, n)
		if err != nil || r.accepted || r.state != (state{2, 0}) {
			t.Fatalf("reserve %d = %+v, %v", n, r, err)
		}
	}
}
