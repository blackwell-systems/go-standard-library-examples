package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
)

// tag::batch[]
type Batch[E any] []E

func (b Batch[E]) Map[R any](f func(E) R) Batch[R] {
	if b == nil {
		return nil
	}
	out := make(Batch[R], len(b))
	for i, v := range b {
		out[i] = f(v)
	}
	return out
}

// end::batch[]

func main() {
	// tag::example[]
	numbers := Batch[int]{7, 345}
	var labels Batch[string] = numbers.Map(strconv.Itoa)
	sizes := labels.Map(func(s string) int { return len(s) })
	fmt.Printf("%T %q\n", labels, labels)
	fmt.Printf("%T %d\n", sizes, sizes)
	// end::example[]

	// tag::values[]
	format := numbers.Map[string]
	transform := Batch[int].Map[string]
	fmt.Printf("%T\n%T\n", format, transform)
	fmt.Println(format(strconv.Itoa), transform(numbers, strconv.Itoa))
	// end::values[]

	// tag::rand[]
	type Count int
	r := rand.New(rand.NewPCG(17, 23))
	n := r.N(Count(7))
	fmt.Printf("%T %d\n", n, n)
	// end::rand[]
}
