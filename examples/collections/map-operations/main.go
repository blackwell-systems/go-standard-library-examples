package main

import (
	"fmt"
	"io"
	"maps"
	"math"
	"os"
)

func run(w io.Writer) error {
	// tag::nan[]
	nan := math.NaN()
	values := map[string]float64{"x": nan}
	same := func(a, b float64) bool {
		return a == b || math.IsNaN(a) && math.IsNaN(b)
	}
	fmt.Fprintf(w, "NaN value: Equal=%t EqualFunc=%t\n",
		maps.Equal(values, values),
		maps.EqualFunc(values, values, same))

	keys := map[float64]int{nan: 1}
	maps.Copy(keys, map[float64]int{nan: 1})
	maps.DeleteFunc(keys, func(float64, int) bool { return true })
	fmt.Fprintf(w, "NaN keys after DeleteFunc: %d\n", len(keys))
	clear(keys)
	fmt.Fprintf(w, "NaN keys after clear: %d\n", len(keys))
	// end::nan[]

	// tag::shallow-map[]
	source := map[string][]int{"x": {1, 2}}
	cloned := maps.Clone(source)
	cloned["x"][0] = 7
	cloned["x"] = []int{9}
	fmt.Fprintf(w, "source: %v cloned: %v\n", source, cloned)
	// end::shallow-map[]

	// tag::copy-delete[]
	stock := map[string]int{"elm": 2, "oak": 1}
	maps.Copy(stock, map[string]int{"ash": 4, "oak": 3})
	fmt.Fprintf(w, "after Copy: %v\n", stock)
	maps.DeleteFunc(stock, func(_ string, n int) bool {
		return n < 3
	})
	fmt.Fprintf(w, "after DeleteFunc: %v\n", stock)
	// end::copy-delete[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
