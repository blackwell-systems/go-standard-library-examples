package main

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
	if ops[0](2) != 2 || op(3) != 3 || (<-ch)(4) != 4 {
		panic("unexpected instantiated function behavior")
	}
	// end::contexts[]
}
