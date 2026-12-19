package main

import "fmt"

// tag::types[]
type Count int

func (c Count) String() string {
	return fmt.Sprintf("%d items", int(c))
}

type Number interface {
	~int | ~float64
}

type DescribedCount interface {
	~int
	fmt.Stringer
}

// end::types[]

// tag::functions[]
func Double[T Number](v T) T { return v + v }

func Describe[T DescribedCount](v T) string {
	return v.String()
}

// end::functions[]

// tag::example[]
func main() {
	c := Double(Count(4))
	fmt.Printf("%T: %d\n", c, c)
	fmt.Println(Double(1.5))
	fmt.Println(Describe(c))
}

// end::example[]
