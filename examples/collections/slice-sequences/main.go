package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

func run(w io.Writer) error {
	// tag::reverse-indices[]
	values := []int{3, 1, 2, 4}
	for i, v := range slices.Backward(values) {
		fmt.Fprintf(w, "index %d: %d\n", i, v)
	}
	sorted := slices.Sorted(slices.Values(values))
	fmt.Fprintf(w, "sorted: %v source: %v\n", sorted, values)
	// end::reverse-indices[]

	// tag::chunks[]
	for chunk := range slices.Chunk(values, 3) {
		fmt.Fprintf(w, "chunk: %v len=%d cap=%d\n",
			chunk, len(chunk), cap(chunk))
		chunk[0] = 0
		_ = append(chunk, 9)
	}
	fmt.Fprintf(w, "source: %v\n", values)
	// end::chunks[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
