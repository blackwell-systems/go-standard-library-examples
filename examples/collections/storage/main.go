package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::ownership[]
func ownership() (int, int, int, int) {
	source := make([]int, 2, 4)
	copy(source, []int{10, 20})
	clipped := slices.Clip(source)
	cloned := slices.Clone(source)
	clipped[0] = 30
	cloned[0] = 40
	return source[0], cloned[0], len(clipped), cap(clipped)
}

// end::ownership[]

// tag::reserve[]
func reserve(s []int, n int) []int {
	return slices.Grow(s, n)
}

// end::reserve[]

func run(w io.Writer) error {
	shared, independent, length, capacity := ownership()
	if _, err := fmt.Fprintf(w,
		"source=%d clone=%d clip len=%d cap=%d\n",
		shared, independent, length, capacity); err != nil {
		return err
	}
	empty := reserve(nil, 0)
	grown := reserve(nil, 4)
	_, err := fmt.Fprintf(w,
		"zero growth nil=%t positive growth nil=%t len=%d enough=%t\n",
		empty == nil, grown == nil, len(grown), cap(grown) >= 4)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
