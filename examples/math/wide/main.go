package main

import (
	"fmt"
	"io"
	"math"
	"math/bits"
	"os"
)

// tag::counter-add[]
func addCounter(hi, lo, delta uint64) (uint64, uint64, bool) {
	lo, carry := bits.Add64(lo, delta, 0)
	hi, carry = bits.Add64(hi, 0, carry)
	return hi, lo, carry == 0
}

// end::counter-add[]

// tag::checked-division[]
func divideWord(hi, lo, y uint64) (uint64, uint64, bool) {
	if y == 0 || hi >= y {
		return 0, 0, false
	}
	q, r := bits.Div64(hi, lo, y)
	return q, r, true
}

// end::checked-division[]

func run(out io.Writer) error {
	for _, high := range []uint64{7, math.MaxUint64} {
		hi, lo, ok := addCounter(high, math.MaxUint64, 1)
		if _, err := fmt.Fprintf(out,
			"counter: hi=%d lo=%d ok=%t\n", hi, lo, ok); err != nil {
			return err
		}
	}
	// tag::borrow-propagation[]
	lo, borrow := bits.Sub64(0, 1, 0)
	hi, borrow := bits.Sub64(8, 0, borrow)
	if _, err := fmt.Fprintf(out, "subtract: hi=%d lo=%d borrow=%d\n",
		hi, lo, borrow); err != nil {
		return err
	}
	// end::borrow-propagation[]
	// tag::full-product[]
	hi, lo = bits.Mul64(math.MaxUint64, 2)
	if _, err := fmt.Fprintf(out,
		"product: hi=%d lo=%d\n", hi, lo); err != nil {
		return err
	}
	// end::full-product[]
	// tag::remainder-only[]
	q, r, ok := divideWord(1, 0, 2)
	if _, err := fmt.Fprintf(out,
		"division: q=%d r=%d ok=%t\n", q, r, ok); err != nil {
		return err
	}
	_, _, ok = divideWord(2, 0, 2)
	_, err := fmt.Fprintf(out, "quotient fits=%t remainder=%d\n",
		ok, bits.Rem64(2, 0, 2))
	// end::remainder-only[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
