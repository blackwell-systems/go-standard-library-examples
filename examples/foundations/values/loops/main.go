package main

import "fmt"

// tag::forms[]
func forms() {
	for i := 0; i < 3; i++ {
		fmt.Println("clause:", i)
	}
	n := 8
	for n > 1 {
		n /= 2
		fmt.Println("condition:", n)
	}
	for i := range 3 {
		fmt.Println("integer range:", i)
	}
}

// end::forms[]

// tag::collections[]
func collections() {
	values := []int{4, 6, 8}
	for i, v := range values {
		fmt.Println("element:", i, v)
	}
	var i int
	for i = range values {
	}
	fmt.Println("reused index:", i)
}

// end::collections[]

func main() {
	forms()
	collections()
}
