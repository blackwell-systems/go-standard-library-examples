package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
)

func run(w io.Writer) error {
	// tag::commit[]
	var b bytes.Buffer
	b.WriteString("n=")
	b.Grow(24)
	p := strconv.AppendInt(b.AvailableBuffer(), 42, 10)
	p = append(p, '\n')
	fmt.Fprintf(w, "before Write: %q len=%d\n", b.String(), b.Len())
	b.Write(p)
	fmt.Fprintf(w, "after Write:  %q len=%d\n", b.String(), b.Len())
	// end::commit[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
