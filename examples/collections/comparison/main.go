package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
)

// tag::compare[]
func compare() (bool, int, bool) {
	a, b := []int{1, 2}, []int{1, 3}
	equal := slices.Equal(a, b)
	order := slices.Compare(a, b)
	cross := slices.EqualFunc(a, []string{"1", "2"},
		func(n int, s string) bool { return strconv.Itoa(n) == s })
	return equal, order, cross
}

// end::compare[]

func run(w io.Writer) error {
	equal, order, cross := compare()
	if _, err := fmt.Fprintf(w, "equal=%t order=%d cross=%t\n",
		equal, order, cross); err != nil {
		return err
	}
	nan := []float64{math.NaN()}
	_, err := fmt.Fprintf(w, "NaN equal=%t ordered=%d\n",
		slices.Equal(nan, nan), slices.Compare(nan, nan))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
