package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
)

// tag::example[]
func main() {
	p := []byte("ready\n")
	var buf bytes.Buffer
	var dst io.Writer = &buf
	n, err := dst.Write(p)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("buffer: n=%d data=%q\n", n, buf.String())

	dst = io.Discard
	n, err = dst.Write(p)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("discard: n=%d\n", n)
}

// end::example[]
