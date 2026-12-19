package main

import "fmt"

// tag::example[]
func main() {
	var perIteration []func() int
	for i := 0; i < 3; i++ {
		perIteration = append(perIteration, func() int { return i })
	}
	fmt.Println(perIteration[0](), perIteration[1](), perIteration[2]())

	var shared []func() int
	var i int
	for i = 0; i < 3; i++ {
		shared = append(shared, func() int { return i })
	}
	fmt.Println(shared[0](), shared[1](), shared[2]())
}

// end::example[]
