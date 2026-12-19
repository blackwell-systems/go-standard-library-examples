package main

import "fmt"

// tag::example[]
func main() {
	x := 10
	p := &x
	q := p
	*q = 20
	v := *p
	v++
	fmt.Println("shared:", x, *p, *q)
	fmt.Println("copied:", v)
	q = new(int)
	*q = 30
	fmt.Println("rebound:", *p, *q, p == q)
	var absent *int
	fmt.Println("nil:", absent == nil)
}

// end::example[]
