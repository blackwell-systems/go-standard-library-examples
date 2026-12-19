package main

import (
	"fmt"
	"unicode/utf8"
)

// tag::example[]
func main() {
	s := "\xff\uFFFD"
	fmt.Printf("bytes: % x\n", s)
	fmt.Println("valid:", utf8.ValidString(s))
	for i, r := range s {
		_, width := utf8.DecodeRuneInString(s[i:])
		fmt.Printf("%d: %U, width %d\n", i, r, width)
	}
}

// end::example[]
