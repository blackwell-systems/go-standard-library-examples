package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

var (
	errWork  = errors.New("task failed")
	errClose = errors.New("resource close failed")
	errGone  = errors.New("client disconnected")
)

type task func(context.Context) error

// tag::join-then-close[]
func execute(ctx context.Context, work []task,
	closeOwned func() error) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	if ctx.Err() != nil {
		return errors.Join(context.Cause(ctx), closeOwned())
	}
	var wg sync.WaitGroup
	for _, fn := range work {
		wg.Go(func() {
			if err := fn(ctx); err != nil {
				cancel(err)
			}
		})
	}
	wg.Wait()
	return errors.Join(context.Cause(ctx), closeOwned())
}

// end::join-then-close[]

func run(w io.Writer) error {
	// tag::use[]
	entered := make(chan struct{})
	var events []string
	err := execute(context.Background(), []task{
		func(context.Context) error {
			<-entered
			return errWork
		},
		func(ctx context.Context) error {
			close(entered)
			<-ctx.Done()
			events = append(events, "second task finished")
			return nil
		},
	}, func() error {
		events = append(events, "resource closed")
		return errClose
	})
	fmt.Fprintf(w, "%q\n%q\n", events, err)

	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errGone)
	calls, closed := 0, 0
	err = execute(ctx, []task{
		func(context.Context) error { calls++; return nil },
	}, func() error { closed++; return nil })
	fmt.Fprintf(w, "%d calls, %d close, %q\n", calls, closed, err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
