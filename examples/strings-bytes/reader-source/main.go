package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::mutable[]
	source := []byte("abc")
	shared := bytes.NewReader(source)
	stable := bytes.NewReader(bytes.Clone(source))
	source[0] = 'X'
	fmt.Fprint(w, "shared: ")
	if _, err := shared.WriteTo(w); err != nil {
		return err
	}
	fmt.Fprint(w, "\nstable: ")
	if _, err := stable.WriteTo(w); err != nil {
		return err
	}
	fmt.Fprintln(w)
	// end::mutable[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
