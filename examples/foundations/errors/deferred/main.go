package main

import "fmt"

// tag::example[]
func inspect() (result int) {
	n := 1
	defer fmt.Println("argument:", n)
	defer func() {
		fmt.Println("captured:", n)
		result += n
	}()
	n = 3
	return 10
}

func main() {
	fmt.Println("result:", inspect())
}

// end::example[]
