package main

import (
	"fmt"
	"io"
	"log"
	"strings"
)

// tag::example[]
func main() {
	src := strings.NewReader("ABCDEFGH")
	r := &io.LimitedReader{R: src, N: 4}
	for range 2 {
		buf := make([]byte, 3)
		n, err := r.Read(buf)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%q remaining=%d\n", buf[:n], r.N)
	}
	rest, err := io.ReadAll(r)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("limited remainder=%q\n", rest)

	tail, err := io.ReadAll(src)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("source remainder=%q\n", tail)
}

// end::example[]
