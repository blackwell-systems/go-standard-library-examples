package main

import (
	"fmt"
	"io"
	"strings"
)

// tag::example[]
func main() {
	src := strings.NewReader("ABCD")
	r := io.NopCloser(src)
	_, forwards := r.(io.WriterTo)
	fmt.Printf("WriterTo: %v\n", forwards)
	fmt.Printf("close: %v\n", r.Close())
	data, err := io.ReadAll(r)
	fmt.Printf("after close: %q %v\n", data, err)
}

// end::example[]
