package main

import (
	"fmt"
	"io"
	"strings"
)

// tag::example[]
func main() {
	src := strings.NewReader("ABCDEFGH")
	r := io.NewSectionReader(src, 2, 4)
	outer, base, length := r.Outer()
	fmt.Printf("size=%d same=%v base=%d length=%d\n",
		r.Size(), outer == src, base, length)
	p := make([]byte, 3)
	n, err := r.ReadAt(p, 2)
	fmt.Printf("ReadAt: %q %v\n", p[:n], err)
	n, err = r.Read(p)
	fmt.Printf("Read: %q %v\n", p[:n], err)
	pos, err := r.Seek(-2, io.SeekEnd)
	fmt.Printf("Seek: %d %v\n", pos, err)
	data, err := io.ReadAll(r)
	fmt.Printf("rest: %q %v\n", data, err)
	n, err = src.Read(p)
	fmt.Printf("source: %q %v\n", p[:n], err)
}

// end::example[]
