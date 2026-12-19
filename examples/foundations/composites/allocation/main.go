package main

import "fmt"

// tag::example[]
func counter(start int) *int {
	n := start
	return &n
}

func main() {
	p := new(int)
	q := counter(7)
	*q++
	m := new(map[string]int)
	fmt.Println("new:", *p, *m == nil)
	*m = make(map[string]int)
	(*m)["count"] = *q
	fmt.Println("initialized:", (*m)["count"])
	r := new(123)
	fmt.Println("expression:", *r)
}

// end::example[]
