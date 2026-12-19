package main

import (
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
)

// tag::filter[]
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// end::filter[]

// tag::transform[]
func Transform[A, B any](seq iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(yield func(B) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

// end::transform[]

// tag::take[]
func Take[V any](seq iter.Seq[V], n int) iter.Seq[V] {
	return func(yield func(V) bool) {
		if n <= 0 {
			return
		}
		left := n
		for v := range seq {
			left--
			if !yield(v) || left == 0 {
				return
			}
		}
	}
}

// end::take[]

// tag::parse[]
func Parse(seq iter.Seq[string]) iter.Seq2[int, error] {
	return func(yield func(int, error) bool) {
		for s := range seq {
			n, err := strconv.Atoi(s)
			if !yield(n, err) || err != nil {
				return
			}
		}
	}
}

// end::parse[]

func main() {
	// tag::pipeline[]
	values := slices.Values([]int{1, 2, 3, 4, 5, 6})
	visited := 0
	even := Filter(values, func(n int) bool {
		visited++
		return n%2 == 0
	})
	text := Transform(even, strconv.Itoa)
	labels := slices.Collect(Take(text, 2))
	fmt.Printf("%q after visiting %d values\n", labels, visited)
	m := map[string]int{"west": 3, "east": 2}
	fmt.Println(slices.Sorted(maps.Keys(m)))
	// end::pipeline[]
	// tag::errors[]
	input := slices.Values([]string{"12", "bad", "34"})
	for n, err := range Parse(input) {
		if err != nil {
			fmt.Println("invalid:", errors.Is(err, strconv.ErrSyntax))
			continue
		}
		fmt.Println(n)
	}
	// end::errors[]
}
