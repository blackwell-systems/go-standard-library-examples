package main

import "fmt"

// tag::example[]
func main() {
	var flags uint8 = 0b0010
	const mask uint8 = 1 << 2
	fmt.Printf("initial: %04b\n", flags)
	flags |= mask
	fmt.Printf("set:     %04b\n", flags)
	fmt.Println("present:", flags&mask != 0)
	flags ^= mask
	fmt.Printf("toggle:  %04b\n", flags)
	flags |= mask
	flags &^= mask
	fmt.Printf("clear:   %04b\n", flags)
	var signed int8 = -7
	fmt.Println("shift and divide:", signed>>1, signed/2)
}

// end::example[]
