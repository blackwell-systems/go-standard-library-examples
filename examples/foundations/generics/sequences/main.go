package main

import (
	"fmt"
	"iter"
	"slices"
)

// tag::sequence[]
func All[V any](values []V) iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

func Indexed[V any](values []V) iter.Seq2[int, V] {
	return func(yield func(int, V) bool) {
		for i, v := range values {
			if !yield(i, v) {
				return
			}
		}
	}
}

// end::sequence[]

// tag::single-use[]
func Remaining[V any](values []V) iter.Seq[V] {
	i := 0
	return func(yield func(V) bool) {
		for i < len(values) {
			v := values[i]
			i++
			if !yield(v) {
				return
			}
		}
	}
}

// end::single-use[]

func main() {
	// tag::example[]
	values := []string{"a", "b", "c"}
	seq := All(values)
	fmt.Println(slices.Collect(seq), slices.Collect(seq))
	for i, v := range Indexed(values) {
		fmt.Println(i, v)
	}
	remaining := Remaining(values)
	for v := range remaining {
		fmt.Println("first", v)
		break
	}
	fmt.Println("rest", slices.Collect(remaining))
	fmt.Println("again", slices.Collect(remaining))
	// end::example[]
}
