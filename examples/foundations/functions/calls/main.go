package main

import "fmt"

// tag::functions[]
func split(total, width int) (whole, rest int) {
	whole = total / width
	rest = total % width
	return whole, rest
}

func transform(value int, apply func(int) int) int {
	return apply(value)
}

func twice(n int) int { return n * 2 }

// end::functions[]

// tag::example[]
func main() {
	whole, rest := split(17, 5)
	fmt.Println(whole, rest)
	fmt.Println(transform(whole, twice))
	fmt.Println(transform(whole, func(n int) int { return n + 1 }))
}

// end::example[]
