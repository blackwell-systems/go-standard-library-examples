package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::peek[]
	b := bytes.NewBufferString("abc")
	view, err := b.Peek(5)
	fmt.Fprintf(w, "Peek: %q error=%v len=%d\n", view, err, b.Len())
	view[0] = 'X'
	first := b.Next(1)
	fmt.Fprintf(w, "Next: %q left=%q len=%d\n", first, b.String(), b.Len())
	// end::peek[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
