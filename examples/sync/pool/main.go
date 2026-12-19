package main

import (
	"bytes"
	"fmt"
	"sync"
)

// tag::pool[]
var buffers = sync.Pool{
	New: func() any { return new(bytes.Buffer) },
}

func label(name string) string {
	b := buffers.Get().(*bytes.Buffer)
	b.Reset()
	defer func() {
		if b.Cap() <= 4096 {
			b.Reset()
			buffers.Put(b)
		}
	}()
	b.WriteString("service: ")
	b.WriteString(name)
	return b.String()
}

// end::pool[]

func main() {
	first := label("alpha")
	second := label("beta")
	fmt.Println(first)
	fmt.Println(second)
}
