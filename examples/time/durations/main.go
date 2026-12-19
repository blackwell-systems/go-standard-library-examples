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

// tag::duration-rounding[]
func rounded(d time.Duration) (time.Duration, time.Duration) {
	return d.Truncate(time.Second), d.Round(time.Second)
}

// end::duration-rounding[]

func run(w io.Writer) error {
	d, err := time.ParseDuration("-1500ms")
	if err != nil {
		return err
	}
	trunc, round := rounded(d)
	if _, err := fmt.Fprintf(w,
		"duration=%s milliseconds=%d seconds=%.1f\n",
		d, d.Milliseconds(), d.Seconds()); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "truncate=%s round=%s\n",
		trunc, round); err != nil {
		return err
	}
	_, ok := milliseconds(math.MaxInt64)
	_, err = fmt.Fprintf(w, "overflow accepted=%t abs-min-is-max=%t\n",
		ok, time.Duration(math.MinInt64).Abs() == math.MaxInt64)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
