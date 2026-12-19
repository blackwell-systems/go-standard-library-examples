package main

import "fmt"

// tag::constraint[]
type Setter[T any] interface {
	*T
	Set(int)
}

func Initialized[T any, P Setter[T]](n int) *T {
	p := new(T)
	P(p).Set(n)
	return p
}

// end::constraint[]

// tag::counter[]
type Counter struct{ N int }

func (c *Counter) Set(n int) { c.N = n }

// end::counter[]

func main() {
	// tag::example[]
	first := Initialized[Counter](12)
	second := Initialized[Counter](5)
	fmt.Printf("%T %d %d\n", first, first.N, second.N)
	// end::example[]
}
