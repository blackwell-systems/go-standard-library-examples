package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::offset[]
	r := strings.NewReader("abcd")
	p := make([]byte, 2)
	if _, err := r.ReadAt(p, 2); err != nil {
		return err
	}
	fmt.Fprintf(w, "ReadAt: %s len=%d size=%d\n", p, r.Len(), r.Size())
	b, err := r.ReadByte()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "ReadByte: %c len=%d size=%d\n", b, r.Len(), r.Size())
	// end::offset[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
