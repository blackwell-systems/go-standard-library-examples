package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

// tag::float-to-int[]
func floatToInt64(x float64) (int64, bool) {
	if x != math.Trunc(x) || x < -0x1p63 || x >= 0x1p63 {
		return 0, false
	}
	return int64(x), true
}

// end::float-to-int[]

func run(out io.Writer) error {
	limit := float64(math.MaxInt64)
	for _, x := range []float64{
		math.MinInt64, math.Nextafter(limit, 0), limit, 2.5, math.NaN(),
	} {
		n, ok := floatToInt64(x)
		if _, err := fmt.Fprintf(out, "%g: int64=%d/%t\n", x, n, ok); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
