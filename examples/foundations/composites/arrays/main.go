package main

import "fmt"

// tag::example[]
func main() {
	a := [4]byte{0: 7, 3: 9}
	b := a
	fmt.Println("equal:", a == b)
	b[0] = 42
	fmt.Println("original:", a)
	fmt.Println("copy:", b)
	fmt.Println("equal:", a == b)
	c := [...]int{2, 4, 6}
	fmt.Printf("inferred: %T, length %d\n", c, len(c))
}

// end::example[]
