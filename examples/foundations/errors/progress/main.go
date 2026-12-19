package main

import (
	"fmt"
	"io"
	"strings"
)

// tag::example[]
func main() {
	for _, input := range []string{"ABCD", "AB", ""} {
		var header [4]byte
		n, err := io.ReadFull(strings.NewReader(input), header[:])
		fmt.Printf("%q: n=%d err=%v\n", header[:n], n, err)
	}
}

// end::example[]
