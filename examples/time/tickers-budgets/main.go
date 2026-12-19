package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::periodic-owner[]
func periodic(ctx context.Context, period time.Duration,
	work func()) error {
	ticker := time.NewTicker(period)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := ctx.Err(); err != nil {
				return err
			}
			work()
		}
	}
}

// end::periodic-owner[]

func run(w io.Writer) error {
	// tag::periodic-use[]
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := periodic(ctx, time.Millisecond, func() {
		calls++
		if calls == 3 {
			cancel()
		}
	})
	fmt.Fprintln(w, "calls:", calls, "error:", err)
	fmt.Fprintln(w, "Tick(0) is nil:", time.Tick(0) == nil)
	// end::periodic-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
