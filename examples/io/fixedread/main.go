package main

import (
	"fmt"
	"io"
	"strings"
)

// tag::example[]
func main() {
	for _, input := range []string{"", "AB", "ABCDEFGH"} {
		buf := make([]byte, 4)
		n, err := io.ReadFull(strings.NewReader(input), buf)
		fmt.Printf("full %q: %q, %v\n", input, buf[:n], err)
	}

	for _, minLen := range []int{4, 9} {
		buf := make([]byte, 8)
		r := strings.NewReader("ABCDEFGH")
		n, err := io.ReadAtLeast(r, buf, minLen)
		fmt.Printf("min %d: %q, %v\n", minLen, buf[:n], err)
	}
}

// end::example[]
