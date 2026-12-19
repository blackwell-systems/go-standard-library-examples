package main

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"sort"
)

// tag::workers[]
// workers returns the smallest count from 1 to limit that finishes
// jobs when each worker can do perWorker of them.
func workers(jobs, perWorker, limit int) (int, bool) {
	i := sort.Search(limit, func(i int) bool {
		return (i+1)*perWorker >= jobs
	})
	return i + 1, i < limit
}

// end::workers[]

func run(w io.Writer) error {
	// tag::search-directions[]
	numbers := []int{1, 3, 3, 5}
	for _, target := range []int{0, 3, 4, 8} {
		i, found := sort.Find(len(numbers), func(i int) int {
			return cmp.Compare(target, numbers[i])
		})
		j, exists := slices.BinarySearchFunc(numbers, target,
			func(n, target int) int { return cmp.Compare(n, target) })
		fmt.Fprintf(w, "%d: Find=%d %t BinarySearchFunc=%d %t\n",
			target, i, found, j, exists)
	}
	// end::search-directions[]

	// tag::search-nan[]
	values := []float64{2, math.NaN(), 1}
	sort.Float64s(values)
	j, found := slices.BinarySearch(values, math.NaN())
	fmt.Fprintf(w, "NaN: SearchFloat64s=%d BinarySearch=%d %t\n",
		sort.SearchFloat64s(values, math.NaN()), j, found)
	// end::search-nan[]

	// tag::workers-use[]
	count, ok := workers(100, 8, 20)
	fmt.Fprintf(w, "100 jobs, 8 each: %d %t\n", count, ok)
	_, ok = workers(100, 4, 20)
	fmt.Fprintf(w, "100 jobs, 4 each: %t\n", ok)
	// end::workers-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
