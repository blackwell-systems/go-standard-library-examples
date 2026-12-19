package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"time"
)

// tag::measure[]
func measure() (before, after runtime.MemStats) {
	runtime.ReadMemStats(&before)
	runtime.GC()
	runtime.ReadMemStats(&after)
	return
}

// end::measure[]

// tag::policy[]
func policy() (percent, limit, unchanged bool) {
	oldGC := debug.SetGCPercent(100)
	defer debug.SetGCPercent(oldGC)
	oldLimit := debug.SetMemoryLimit(-1)
	defer debug.SetMemoryLimit(oldLimit)
	const target = 1 << 40
	previous := debug.SetMemoryLimit(target)
	percent = debug.SetGCPercent(100) == 100
	limit = previous == oldLimit
	unchanged = debug.SetMemoryLimit(-1) == target
	return
}

// end::policy[]

// tag::history[]
func history() debug.GCStats {
	stats := debug.GCStats{PauseQuantiles: make([]time.Duration, 5)}
	debug.ReadGCStats(&stats)
	return stats
}

// end::history[]

func run(w io.Writer) error {
	a, b := measure()
	p, l, q := policy()
	s := history()
	_, err := fmt.Fprintf(w, "forced-collection=%t cumulative-alloc=%t\npolicy=%t previous-limit=%t query=%t\nquantiles=%d paired-history=%t\n", b.NumForcedGC > a.NumForcedGC, b.TotalAlloc >= a.TotalAlloc, p, l, q, len(s.PauseQuantiles), len(s.Pause) == len(s.PauseEnd))
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
