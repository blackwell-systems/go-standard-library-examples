package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// tag::minimum[]
func Earlier[T cmp.Ordered](a, b T) T {
	if cmp.Less(b, a) {
		return b
	}
	return a
}

type Millis int64

// end::minimum[]

// tag::order[]
type Job struct {
	Priority int
	ID       string
}

func compareJob(a, b Job) int {
	return cmp.Or(cmp.Compare(b.Priority, a.Priority),
		cmp.Compare(a.ID, b.ID))
}

// end::order[]

func main() {
	// tag::example[]
	first := Earlier(Millis(30), Millis(12))
	fmt.Printf("%T %d\n", first, first)
	nan := math.NaN()
	fmt.Println(nan < 1, cmp.Less(nan, 1))
	fmt.Println(nan == nan, cmp.Compare(nan, nan))
	fmt.Println(cmp.Compare(math.Copysign(0, -1), 0))
	jobs := []Job{{2, "b"}, {1, "a"}, {2, "a"}}
	slices.SortFunc(jobs, compareJob)
	fmt.Println(jobs)
	// end::example[]
	// tag::fallback[]
	fmt.Println(cmp.Or("", "local", "default"))
	fmt.Println(cmp.Or[int]())
	var v any = []int{1}
	fmt.Println(cmp.Or[any](nil, v))
	// end::fallback[]
}
