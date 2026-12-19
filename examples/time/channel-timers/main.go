package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::cancelable-delay[]
func delay(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// end::cancelable-delay[]

func run(w io.Writer) error {
	// tag::timer-lifecycle[]
	timer := time.NewTimer(time.Hour)
	fmt.Fprintln(w, "pending:", timer.Stop())
	fmt.Fprintln(w, "stopped:", timer.Stop(), timer.Reset(0))

	<-timer.C
	fmt.Fprintln(w, "received:", timer.Stop(),
		timer.Reset(time.Millisecond))

	time.Sleep(20 * time.Millisecond)
	fmt.Fprintln(w, "expired, not received:", timer.Stop())
	select {
	case <-timer.C:
		fmt.Fprintln(w, "stale value")
	default:
		fmt.Fprintln(w, "nothing to receive")
	}
	// end::timer-lifecycle[]

	// tag::delay-use[]
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	fmt.Fprintln(w, "elapsed:", delay(ctx, time.Millisecond))

	time.AfterFunc(time.Millisecond, cancel)
	fmt.Fprintln(w, "interrupted:", delay(ctx, time.Hour))
	fmt.Fprintln(w, "already canceled:", delay(ctx, 0))
	// end::delay-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
