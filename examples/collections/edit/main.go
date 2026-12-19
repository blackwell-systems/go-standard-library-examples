package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

func run(w io.Writer) error {
	// tag::delete-tail[]
	a, b, c := 1, 2, 3
	original := []*int{&a, &b, &c}
	result := slices.Delete(original, 1, 2)
	fmt.Fprintf(w, "result: %d %d, old last element nil: %t\n",
		*result[0], *result[1], original[2] == nil)
	// end::delete-tail[]

	// tag::insert[]
	buffer := []int{1, 2, 3, 8, 9}
	shared := slices.Insert(buffer[:3], 1, 7)
	fmt.Fprintf(w, "shared: %v buffer: %v\n", shared, buffer)

	buffer = []int{1, 2, 3, 8, 9}
	separate := slices.Insert(slices.Clip(buffer[:3]), 1, 7)
	fmt.Fprintf(w, "separate: %v buffer: %v\n", separate, buffer)
	// end::insert[]

	// tag::compact[]
	numbers := []int{1, 1, 2, 1, 1}
	numbers = slices.Compact(numbers)
	fmt.Fprintf(w, "runs: %v\n", numbers)
	// end::compact[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
