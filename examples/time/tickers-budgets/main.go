package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

// tag::shared-deadline[]
func remaining(deadline, now time.Time) time.Duration {
	return max(0, deadline.Sub(now))
}

// end::shared-deadline[]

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
	start := time.Unix(0, 0)
	deadline := start.Add(time.Second)
	_, err := fmt.Fprintf(w, "remaining=%s then=%s tick nil=%t\n",
		remaining(deadline, start.Add(400*time.Millisecond)),
		remaining(deadline, start.Add(750*time.Millisecond)),
		time.Tick(0) == nil)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
