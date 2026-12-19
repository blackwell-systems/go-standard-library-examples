package main

import (
	"encoding/binary"
	"fmt"
)

// tag::plan[]
func batches(header []byte, limit, width int) (int, bool) {
	if len(header) != 4 || limit < 0 || width <= 0 {
		return 0, false
	}
	size := binary.BigEndian.Uint32(header)
	if uint64(size) > uint64(limit) {
		return 0, false
	}
	n := int(size)
	count := n / width
	if n%width != 0 {
		count++
	}
	return count, true
}

// end::plan[]

// tag::example[]
func main() {
	for _, header := range [][]byte{
		{0, 0, 0, 9}, {0, 0, 0, 0},
		{0, 0, 0, 16}, {0, 0, 0, 17}, {0, 0},
	} {
		n, ok := batches(header, 16, 4)
		fmt.Printf("% x: %d %t\n", header, n, ok)
	}
}

// end::example[]
