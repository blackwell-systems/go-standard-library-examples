package main

import (
	"fmt"
	"io"
	"math"
	"math/cmplx"
	"os"
)

func run(out io.Writer) error {
	// tag::complex-polar[]
	z := complex(3, 4)
	r, theta := cmplx.Polar(z)
	back := cmplx.Rect(r, theta)
	if _, err := fmt.Fprintf(out,
		"magnitude=%.0f conjugate=%v polar match=%t\n",
		r, cmplx.Conj(z), cmplx.Abs(back-z) < 1e-14); err != nil {
		return err
	}
	// end::complex-polar[]

	// tag::complex-branch[]
	for _, sign := range []float64{1, -1} {
		z := complex(-4, math.Copysign(0, sign))
		root := cmplx.Sqrt(z)
		if _, err := fmt.Fprintf(out, "phase/pi=%.0f root=%v\n",
			cmplx.Phase(z)/math.Pi, root); err != nil {
			return err
		}
	}
	// end::complex-branch[]

	// tag::complex-log[]
	z = complex(0.25, 2*math.Pi+0.25)
	w := cmplx.Log(cmplx.Exp(z))
	_, err := fmt.Fprintf(out, "log(exp(z)): wrapped=%t original=%t\n",
		cmplx.Abs(w-complex(0.25, 0.25)) < 1e-14,
		cmplx.Abs(w-z) < 1e-14)
	// end::complex-log[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
