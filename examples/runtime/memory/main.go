package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
)

// tag::measure[]
var sink []byte

func measure() (before, after runtime.MemStats) {
	runtime.ReadMemStats(&before)
	for range 64 {
		sink = make([]byte, 1<<20)
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	return before, after
}

func report(w io.Writer) {
	before, after := measure()
	fmt.Fprintf(w, "allocated: %d MiB\n",
		(after.TotalAlloc-before.TotalAlloc)>>20)
	fmt.Fprintf(w, "heap grew by less than 2 MiB: %t\n",
		after.HeapAlloc < before.HeapAlloc+2<<20)
	fmt.Fprintf(w, "forced collections: %d\n",
		after.NumForcedGC-before.NumForcedGC)
}

// end::measure[]

func run(w io.Writer) error {
	report(w)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
