package main

import (
	"fmt"
	"iter"
	"slices"
)

// tag::tracked[]
func Tracked[V any](values []V, done func()) iter.Seq[V] {
	return func(yield func(V) bool) {
		defer done()
		for _, v := range values {
			if !yield(v) {
				return
			}
		}
	}
}

// end::tracked[]

// tag::equal[]
func Equal[V comparable](a, b iter.Seq[V]) bool {
	nextA, stopA := iter.Pull(a)
	defer stopA()
	nextB, stopB := iter.Pull(b)
	defer stopB()
	for {
		x, okA := nextA()
		y, okB := nextB()
		if okA != okB {
			return false
		}
		if !okA {
			return true
		}
		if x != y {
			return false
		}
	}
}

// end::equal[]

func main() {
	// tag::lifetime[]
	seq := Tracked([]int{0, 4}, func() { fmt.Println("done") })
	next, stop := iter.Pull(seq)
	defer stop()
	v, ok := next()
	fmt.Println(v, ok)
	stop()
	v, ok = next()
	fmt.Println(v, ok)
	// end::lifetime[]
	// tag::pairs[]
	pair, end := iter.Pull2(slices.All([]string{"red"}))
	defer end()
	i, s, valid := pair()
	fmt.Println(i, s, valid)
	i, s, valid = pair()
	fmt.Printf("%d %q %v\n", i, s, valid)
	// end::pairs[]
}
