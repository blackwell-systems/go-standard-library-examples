package main

import (
	"math/rand/v2"
	"slices"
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
	numbers := Batch[int]{12, 34}
	var labels Batch[string] = numbers.Map(strconv.Itoa)
	sizes := labels.Map(func(s string) int { return len(s) })
	if !slices.Equal(labels, []string{"12", "34"}) ||
		!slices.Equal(sizes, []int{2, 2}) {
		panic("unexpected transformation")
	}
	// end::example[]

	// tag::values[]
	format := numbers.Map[string]
	transform := Batch[int].Map[string]
	if !slices.Equal(format(strconv.Itoa),
		transform(numbers, strconv.Itoa)) {
		panic("method value and expression disagree")
	}
	// end::values[]

	// tag::rand[]
	type Count int
	r := rand.New(rand.NewPCG(17, 23))
	var n Count = r.N(Count(7))
	if n < 0 || n >= 7 {
		panic("random value outside requested range")
	}
	// end::rand[]
}
