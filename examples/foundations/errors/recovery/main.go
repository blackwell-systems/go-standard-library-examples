package main

import "fmt"

// tag::example[]
func boundary(work func()) {
	defer func() {
		if p := recover(); p != nil {
			fmt.Println("recovered:", p)
		}
	}()
	work()
	fmt.Println("work returned")
}

func main() {
	boundary(func() {
		defer fmt.Println("release")
		panic("invalid state")
	})
	fmt.Println("caller continues")
}

// end::example[]
