package main

import "fmt"

// tag::function[]
func Identity[T any](v T) T { return v }

type IntOp func(int) int

// end::function[]

func main() {
	// tag::contexts[]
	ops := []IntOp{Identity}
	op := IntOp(Identity)
	ch := make(chan IntOp, 1)
	ch <- Identity
	received := <-ch
	fmt.Printf("%T %T %T\n", ops[0], op, received)
	fmt.Println(ops[0](2), op(3), received(4))
	// end::contexts[]
}
