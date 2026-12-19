package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"time"
)

// tag::checked-milliseconds[]
func milliseconds(n int64) (time.Duration, bool) {
	const unit = int64(time.Millisecond)
	if n > math.MaxInt64/unit || n < math.MinInt64/unit {
		return 0, false
	}
	return time.Duration(n) * time.Millisecond, true
}

// end::checked-milliseconds[]

func run(w io.Writer) error {
	// tag::checked-use[]
	for _, n := range []int64{1500, math.MaxInt64} {
		unchecked := time.Duration(n) * time.Millisecond
		checked, ok := milliseconds(n)
		fmt.Fprintln(w, n, unchecked, checked, ok)
	}
	// end::checked-use[]

	// tag::duration-rounding[]
	d, err := time.ParseDuration("-1500ms")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, d, d.Milliseconds(), d.Seconds())
	fmt.Fprintln(w, d.Truncate(time.Second), d.Round(time.Second))
	lowest := time.Duration(math.MinInt64)
	fmt.Fprintln(w, lowest)
	fmt.Fprintln(w, lowest.Abs())
	// end::duration-rounding[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
