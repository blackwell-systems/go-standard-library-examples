package main

import (
	"fmt"
	"io"
	"os"
	"time"
)

// tag::elapsed-budget[]
func remaining(deadline, now time.Time) time.Duration {
	left := deadline.Sub(now)
	if left < 0 {
		return 0
	}
	return left
}

// end::elapsed-budget[]

func run(w io.Writer) error {
	start := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	deadline := start.Add(time.Second)
	now := start.Add(350 * time.Millisecond)
	_, err := fmt.Fprintf(w, "elapsed=%s remaining=%s expired=%s\n",
		now.Sub(start), remaining(deadline, now),
		remaining(deadline, start.Add(2*time.Second)))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
