package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::delete-tail[]
func deleteMiddle(values []*int) []*int {
	return slices.Delete(values, 1, 2)
}

// end::delete-tail[]

// tag::compact[]
func compactRuns(values []int) []int {
	return slices.Compact(values)
}

// end::compact[]

func run(w io.Writer) error {
	a, b, c := 1, 2, 3
	original := []*int{&a, &b, &c}
	result := deleteMiddle(original)
	if _, err := fmt.Fprintf(w, "result: [%d %d] tail nil=%t\n",
		*result[0], *result[1], original[2] == nil); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "runs: %v\n",
		compactRuns([]int{1, 1, 2, 1, 1}))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
