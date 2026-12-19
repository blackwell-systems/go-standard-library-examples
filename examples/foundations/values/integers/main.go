package main

import "fmt"

// tag::narrow[]
func narrow(v uint16) (uint8, bool) {
	if v > 255 {
		return 0, false
	}
	return uint8(v), true
}

// end::narrow[]

// tag::example[]
func main() {
	var u uint8 = 255
	var s int8 = 127
	fmt.Println("overflow:", u+1, s+1)
	fmt.Println("division:", -7/3, -7%3)
	fmt.Println("fraction:", 7/2, float64(7)/2)
	var length uint16 = 300
	fmt.Println("unchecked:", uint8(length))
	value, ok := narrow(length)
	fmt.Println("checked:", value, ok)
}

// end::example[]
