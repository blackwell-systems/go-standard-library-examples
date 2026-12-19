package main

import "fmt"

// tag::example[]
func main() {
	var x, y float32 = 2, 3
	z := complex(x, y)
	w := 1 - 2i
	product := z * complex64(w)
	fmt.Printf("z: %v (%T)\n", z, z)
	fmt.Printf("parts: %v %v (%T)\n", real(z), imag(z), real(z))
	fmt.Println("product:", product)
	fmt.Println("equal:", product == 8-1i)
}

// end::example[]
