package main

import "fmt"

// tag::constants[]
const step = 3
const fixed int64 = 3

type Priority int

const (
	Low Priority = iota
	Normal
	High
)

// end::constants[]

// tag::example[]
func main() {
	var small uint8 = step
	var wide int64 = step
	var inferred = step
	var narrowed uint8 = uint8(fixed)
	fmt.Printf("step: %T %T %T\n", small, wide, inferred)
	fmt.Printf("fixed: %T -> %T\n", fixed, narrowed)
	fmt.Println("priorities:", Low, Normal, High)
}

// end::example[]
