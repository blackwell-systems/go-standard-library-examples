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

// tag::reset-owned-timer[]
func resetOwnedTimer(timer *time.Timer, d time.Duration) {
	timer.Reset(d)
}

// end::reset-owned-timer[]

func run(w io.Writer) error {
	timer := time.NewTimer(0)
	defer timer.Stop()
	<-timer.C
	if _, err := fmt.Fprintf(w, "channel capacity=%d\n",
		cap(timer.C)); err != nil {
		return err
	}
	resetOwnedTimer(timer, 0)
	<-timer.C
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := fmt.Fprintf(w, "received twice; canceled=%t\n",
		delay(ctx, time.Hour) == context.Canceled)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
