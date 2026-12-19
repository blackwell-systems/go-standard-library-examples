package main

import (
	"fmt"
	"io"
	"math"
	"os"
)

// tag::checked-int8[]
func narrowInt8(x int64) (int8, bool) {
	if x < math.MinInt8 || x > math.MaxInt8 {
		return 0, false
	}
	return int8(x), true
}

// end::checked-int8[]

// tag::checked-uint8[]
func narrowUint8(x int64) (uint8, bool) {
	if x < 0 || x > math.MaxUint8 {
		return 0, false
	}
	return uint8(x), true
}

// end::checked-uint8[]

func run(out io.Writer) error {
	// tag::integer-wrap[]
	var s int8 = math.MaxInt8
	var u uint8 = math.MaxUint8
	s++
	u++
	if _, err := fmt.Fprintf(out,
		"wrap: signed=%d unsigned=%d\n", s, u); err != nil {
		return err
	}
	// end::integer-wrap[]
	// tag::conversion-admission[]
	for _, x := range []int64{-129, -128, 127, 128, 255, 256} {
		s, sok := narrowInt8(x)
		u, uok := narrowUint8(x)
		if _, err := fmt.Fprintf(out,
			"%d: int8=%d/%t uint8=%d/%t\n",
			x, s, sok, u, uok); err != nil {
			return err
		}
	}
	// end::conversion-admission[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
