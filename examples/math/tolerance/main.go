package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

// tag::near[]
// near reports whether got lies within abs of want, or within
// rel of it as a fraction of the magnitude of want.
func near(got, want, abs, rel float64) bool {
	if math.IsInf(got, 0) || math.IsInf(want, 0) {
		return got == want
	}
	return math.Abs(got-want) <= max(abs, rel*math.Abs(want))
}

// end::near[]

func run(out io.Writer) error {
	// tag::near-use[]
	x := 0x1p-54
	a, b, c := 0.1, 0.2, 0.3
	for _, v := range []struct {
		name      string
		got, want float64
	}{
		{"Exp(x)-1", math.Exp(x) - 1, 0x1p-54},
		{"Expm1(x)", math.Expm1(x), 0x1p-54},
		{"0.1+0.2-0.3", a + b - c, 0},
		{"after 1e20", math.Nextafter(1e20, math.Inf(1)), 1e20},
		{"NaN", math.NaN(), 1},
	} {
		if _, err := fmt.Fprintf(out, "%s: absolute=%t relative=%t\n",
			v.name, near(v.got, v.want, 1e-9, 0),
			near(v.got, v.want, 0, 1e-9)); err != nil {
			return err
		}
	}
	// end::near-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
