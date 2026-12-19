package main

import "fmt"

// tag::function[]
func Equal[T comparable](a, b T) bool { return a == b }

// end::function[]

// tag::example[]
func main() {
	fmt.Println(Equal(3, 3))
	fmt.Println(Equal[any]("go", "go"))
	fmt.Println(Equal[any](3, "3"))
}

// end::example[]
