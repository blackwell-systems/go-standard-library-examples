package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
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
	errPrice = errors.New("price lookup failed")
	errStock = errors.New("stock lookup failed")
	errAudit = errors.New("audit entry not written")
	errGone  = errors.New("client disconnected")
)

func collect(ctx context.Context, w io.Writer) {
	// tag::collect-use[]
	stockDone := make(chan struct{})
	results := collectAll(ctx, []task{
		func(context.Context) error {
			<-stockDone // finish after the second task
			return errPrice
		},
		func(context.Context) error {
			defer close(stockDone)
			return errStock
		},
		func(context.Context) error { return nil },
	})
	for i, err := range results {
		fmt.Fprintf(w, "task %d: %v\n", i, err)
	}
	fmt.Fprintf(w, "joined: %q\n", errors.Join(results...))
	// end::collect-use[]
}

func stopPeers(ctx context.Context, w io.Writer) {
	// tag::fail-use[]
	started := make(chan struct{})
	var peer []string // written by the second task only
	err := failFast(ctx, []task{
		func(context.Context) error {
			<-started
			return errStock
		},
		func(ctx context.Context) error {
			close(started)
			<-ctx.Done()
			peer = append(peer, "canceled: "+
				context.Cause(ctx).Error())
			peer = append(peer, "reservation returned")
			return errAudit
		},
	})
	fmt.Fprintf(w, "peer: %q\n", peer)
	fmt.Fprintln(w, "group:", err)

	parent, cancel := context.WithCancelCause(ctx)
	cancel(errGone)
	calls := 0
	err = failFast(parent, []task{
		func(context.Context) error { calls++; return nil },
	})
	fmt.Fprintf(w, "canceled parent: %v, %d calls\n", err, calls)
	// end::fail-use[]
}

func run(w io.Writer) error {
	ctx := context.Background()
	collect(ctx, w)
	stopPeers(ctx, w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
