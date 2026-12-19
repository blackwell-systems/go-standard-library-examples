package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
)

type resource struct {
	token chan struct{}
}

func newResource() *resource {
	r := &resource{token: make(chan struct{}, 1)}
	r.token <- struct{}{}
	return r
}

func (r *resource) release() { r.token <- struct{}{} }

// tag::opposed-acquisition[]
func (r *resource) acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.token:
		return nil
	}
}

func takeBoth(ctx context.Context, first, second *resource,
	held *sync.WaitGroup) error {
	if err := first.acquire(ctx); err != nil {
		return err
	}
	defer first.release()
	held.Done()
	held.Wait() // until each task holds its first resource
	if err := second.acquire(ctx); err != nil {
		return err
	}
	defer second.release()
	return nil
}

// end::opposed-acquisition[]

// tag::ordered-acquisition[]
func ordered(ctx context.Context, a, b *resource,
	work func()) error {
	if err := a.acquire(ctx); err != nil {
		return err
	}
	defer a.release()
	if err := b.acquire(ctx); err != nil {
		return err
	}
	defer b.release()
	work()
	return nil
}

// end::ordered-acquisition[]

func run(w io.Writer) error {
	// tag::use[]
	a, b := newResource(), newResource()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var held sync.WaitGroup
	held.Add(2)
	one, two := make(chan error), make(chan error)
	go func() { one <- takeBoth(ctx, a, b, &held) }()
	go func() {
		two <- takeBoth(context.Background(), b, a, &held)
	}()
	held.Wait()
	fmt.Fprintln(w, "free:", len(a.token), len(b.token))
	cancel()
	fmt.Fprintln(w, "task one:", <-one)
	fmt.Fprintln(w, "task two:", <-two)

	transfers := 0
	for range 2 {
		go func() {
			one <- ordered(context.Background(), a, b,
				func() { transfers++ })
		}()
	}
	err1, err2 := <-one, <-one // both transfers have finished
	fmt.Fprintln(w, "same order:", err1, err2, transfers)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
