package main

import "fmt"

// tag::function[]
func adjust(values ...int) (count int, absent bool) {
	if len(values) > 0 {
		values[0]++
	}
	return len(values), values == nil
}

// end::function[]

// tag::example[]
func main() {
	fmt.Println(adjust())
	fmt.Println(adjust([]int{}...))
	fmt.Println(adjust(2, 4))
	values := []int{2, 4}
	fmt.Println(adjust(values...))
	fmt.Println(values)
}

// end::example[]
