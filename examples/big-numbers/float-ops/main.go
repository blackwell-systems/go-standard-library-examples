package main

import (
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
)

func run(out io.Writer) error {
	// tag::decimal-parse[]
	decimal, _, err := big.ParseFloat("0.1", 10, 128,
		big.ToNearestEven)
	if err != nil {
		return err
	}
	binary := new(big.Float).SetPrec(128).SetFloat64(0.1)
	if _, err := fmt.Fprintf(out, "decimal < widened=%t\n",
		decimal.Cmp(binary) < 0); err != nil {
		return err
	}
	// end::decimal-parse[]
	// tag::receiver-precision[]
	a, b := big.NewFloat(1), big.NewFloat(0.125)
	z := new(big.Float).SetPrec(3).SetMode(big.ToNearestEven)
	z.Add(a, b)
	if _, err := fmt.Fprintf(out, "sum=%s accuracy=%s\n",
		z.Text('f', 2), z.Acc()); err != nil {
		return err
	}
	// end::receiver-precision[]
	// tag::narrowing-midpoint[]
	small := new(big.Float).SetPrec(128).SetFloat64(
		math.SmallestNonzeroFloat64)
	small.Mul(small, big.NewFloat(0.75))
	f, acc := small.Float64()
	if _, err := fmt.Fprintf(out, "subnormal bits=%016x %s\n",
		math.Float64bits(f), acc); err != nil {
		return err
	}
	// end::narrowing-midpoint[]
	// tag::integer-conversion[]
	v := big.NewFloat(-2.75)
	i, acc := v.Int(nil)
	r, _ := v.Rat(nil)
	_, err = fmt.Fprintf(out, "integer=%s %s rational=%s\n",
		i, acc, r.RatString())
	// end::integer-conversion[]
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
