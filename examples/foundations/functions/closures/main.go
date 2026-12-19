package main

import "fmt"

// tag::function[]
func counter(start int) func() int {
	return func() int {
		start++
		return start
	}
}

// end::function[]

// tag::example[]
func main() {
	a := counter(0)
	b := counter(10)
	alias := a
	fmt.Println(a(), b(), alias(), a())
}

// end::example[]
