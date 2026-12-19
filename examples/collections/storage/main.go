package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

func run(w io.Writer) error {
	// tag::ownership[]
	source := make([]int, 2, 4)
	copy(source, []int{10, 20})
	clipped := slices.Clip(source)
	cloned := slices.Clone(source)
	clipped[0] = 30
	cloned[0] = 40
	clipped = append(clipped, 50)
	fmt.Fprintf(w, "source array: %v\nclipped: %v\ncloned: %v\n",
		source[:4], clipped, cloned)
	// end::ownership[]

	// tag::reserve[]
	var names []string
	zero := slices.Grow(names, 0)
	grown := slices.Grow(names, 3)
	fmt.Fprintf(w, "nil after Grow by 0: %t, by 3: %t\n",
		zero == nil, grown == nil)
	fmt.Fprintf(w, "length: %d, room for 3: %t\n",
		len(grown), cap(grown)-len(grown) >= 3)
	// end::reserve[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
