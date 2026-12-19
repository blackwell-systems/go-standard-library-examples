package main

import (
	"bytes"
	"fmt"
)

// tag::example[]
func main() {
	var b bytes.Buffer
	b.WriteString("head")
	borrowed := b.Bytes()
	owned := make([]byte, len(borrowed))
	copy(owned, borrowed)
	borrowed[0] = 'H'
	fmt.Printf("buffer: %q, owned: %q\n", b.String(), owned)
	b.Reset()
	b.WriteString("next")
	fmt.Printf("buffer: %q, owned: %q\n", b.String(), owned)
}

// end::example[]
