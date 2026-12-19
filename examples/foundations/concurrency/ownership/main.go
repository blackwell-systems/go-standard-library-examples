package main

import (
	"fmt"
	"slices"
)

// tag::snapshot[]
func snapshot(src []byte) <-chan []byte {
	out := make(chan []byte, 1)
	out <- slices.Clone(src)
	close(out)
	return out
}

// end::snapshot[]

// tag::publish[]
func publish() int {
	ready := make(chan struct{})
	var value int
	go func() {
		value = 42
		close(ready)
	}()
	<-ready
	return value
}

// end::publish[]

func main() {
	buf := []byte{1, 2, 3}
	out := snapshot(buf)
	buf[0] = 9
	fmt.Println(<-out, buf)
	fmt.Println(publish())
}
