package main

import "fmt"

// tag::clone[]
func Clone[S ~[]E, E any](s S) S {
	if s == nil {
		return nil
	}
	out := make(S, len(s))
	copy(out, s)
	return out
}

type Samples []int

// end::clone[]

// tag::function[]
func Identity[T any](v T) T { return v }

// end::function[]

func main() {
	// tag::example[]
	original := Samples{3, 5}
	cloned := Clone(original)
	cloned[0] = 9
	var _ Samples = Clone[Samples](original)
	fmt.Printf("%T %v %v\n", cloned, cloned, original)
	var identity func(int) int = Identity
	fmt.Println(identity(7))
	// end::example[]
}
