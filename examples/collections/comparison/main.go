package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
)

func run(w io.Writer) error {
	// tag::compare[]
	a, b := []int{1, 2}, []int{1, 3}
	fmt.Fprintf(w, "equal=%t order=%d shorter=%d\n",
		slices.Equal(a, b), slices.Compare(a, b),
		slices.Compare(a[:1], a))

	same := slices.EqualFunc(a, []string{"1", "2"},
		func(n int, s string) bool { return strconv.Itoa(n) == s })
	fmt.Fprintf(w, "same text=%t\n", same)

	nan := []float64{math.NaN()}
	fmt.Fprintf(w, "NaN: equal=%t order=%d contains=%t\n",
		slices.Equal(nan, nan), slices.Compare(nan, nan),
		slices.Contains(nan, nan[0]))
	// end::compare[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
