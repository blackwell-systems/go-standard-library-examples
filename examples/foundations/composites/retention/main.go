package main

import "fmt"

// tag::example[]
func main() {
	packet := make([]byte, 1024)
	copy(packet, "head")
	view := packet[:4:4]
	owned := make([]byte, len(view))
	copy(owned, view)
	packet[0] = 'H'
	fmt.Printf("view: %q, cap %d\n", view, cap(view))
	fmt.Printf("copy: %q, cap %d\n", owned, cap(owned))
}

// end::example[]
