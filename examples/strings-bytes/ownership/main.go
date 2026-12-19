package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::ownership[]
	source := []byte("a=b=c")
	head, tail, found := bytes.CutLast(source, []byte("="))
	if !found {
		return fmt.Errorf("no separator in %q", source)
	}
	kept := bytes.Clone(tail)

	tail[0] = 'C'
	fmt.Fprintf(w, "source=%s tail=%s kept=%s\n", source, tail, kept)

	head = append(head, "!!"...)
	fmt.Fprintf(w, "head=%s source=%s tail=%s kept=%s\n",
		head, source, tail, kept)
	// end::ownership[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
