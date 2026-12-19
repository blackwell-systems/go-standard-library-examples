package main

import "fmt"

// tag::concrete[]
func firstInt(xs []int) (int, bool) {
	if len(xs) == 0 {
		return 0, false
	}
	return xs[0], true
}

// end::concrete[]

// tag::generic[]
func First[T any](xs []T) (T, bool) {
	if len(xs) == 0 {
		var zero T
		return zero, false
	}
	return xs[0], true
}

// end::generic[]

// tag::example[]
func main() {
	numbers := []int{7, 9}
	fmt.Println(firstInt(numbers))
	fmt.Println(First[int](numbers))
	fmt.Println(First([]string{"go", "types"}))
	fmt.Println(First([]int(nil)))
	fmt.Println(First([]int{0}))
}

// end::example[]
