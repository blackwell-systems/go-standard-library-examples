package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::reverse-indices[]
func reverseIndices(values []int) []int {
	var indices []int
	for i := range slices.Backward(values) {
		indices = append(indices, i)
	}
	return indices
}

// end::reverse-indices[]

// tag::chunks[]
func chunkSizes(values []int, size int) [][2]int {
	var sizes [][2]int
	for chunk := range slices.Chunk(values, size) {
		sizes = append(sizes, [2]int{len(chunk), cap(chunk)})
	}
	return sizes
}

// end::chunks[]

func run(w io.Writer) error {
	x := []int{3, 1, 2, 4}
	indices := reverseIndices(x)
	if _, err := fmt.Fprintf(w, "backward indices: %v\n", indices); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "sorted: %v chunks: %v\n",
		slices.Sorted(slices.Values(x)), chunkSizes(x, 3))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
