package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

// tag::wrappers[]
type readerOnly struct{ io.Reader }
type writerOnly struct{ io.Writer }

// end::wrappers[]

// tag::example[]
func main() {
	const input = "ABCDEFGH"
	var dst bytes.Buffer

	n, err := io.Copy(&dst, strings.NewReader(input))
	fmt.Printf("all: %d %q %v\n", n, dst.String(), err)

	for _, size := range []int64{4, 10} {
		dst.Reset()
		src := strings.NewReader(input)
		n, err := io.CopyN(&dst, src, size)
		fmt.Printf("n=%d: %d %q %v remaining=%d\n",
			size, n, dst.String(), err, src.Len())
	}

	dst.Reset()
	src := readerOnly{strings.NewReader(input)}
	out := writerOnly{&dst}
	buf := make([]byte, 3)
	n, err = io.CopyBuffer(out, src, buf)
	fmt.Printf("buffer: %d %q %v\n", n, dst.String(), err)
}

// end::example[]
