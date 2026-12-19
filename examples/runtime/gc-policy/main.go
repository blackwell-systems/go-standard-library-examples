package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"time"
)

// tag::policy[]
func policy(w io.Writer) {
	oldLimit := debug.SetMemoryLimit(1 << 30)
	defer debug.SetMemoryLimit(oldLimit)
	oldPercent := debug.SetGCPercent(50)
	defer debug.SetGCPercent(oldPercent)

	// A negative argument reads the limit without changing it.
	fmt.Fprintln(w, "limit:", debug.SetMemoryLimit(-1)>>20, "MiB")
	// For the percentage, it would disable the collector instead.
	fmt.Fprintln(w, "percent:", debug.SetGCPercent(50))
}

// end::policy[]

// tag::history[]
func history(w io.Writer) {
	runtime.GC() // so that the history has an entry
	stats := debug.GCStats{
		PauseQuantiles: make([]time.Duration, 5),
	}
	debug.ReadGCStats(&stats)

	q := stats.PauseQuantiles
	fmt.Fprintln(w, "an end time for each pause:",
		len(stats.Pause) == len(stats.PauseEnd))
	fmt.Fprintln(w, "minimum <= median <= maximum:",
		q[0] <= q[2] && q[2] <= q[4])
}

// end::history[]

func run(w io.Writer) error {
	policy(w)
	history(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
