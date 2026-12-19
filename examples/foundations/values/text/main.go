package main

import "fmt"

// tag::example[]
func main() {
	s := "Aé界"
	fmt.Printf("bytes: %d, % x\n", len(s), s)
	fmt.Printf("index 1: %02x (%T)\n", s[1], s[1])
	for i, r := range s {
		fmt.Printf("%d: %U\n", i, r)
	}
	fmt.Printf("complete: %q\n", s[1:3])
	fmt.Printf("partial: % x\n", s[1:2])
	fmt.Println("same text bytes:", "é" == "e\u0301")
}

// end::example[]
