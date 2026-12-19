package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::convert[]
	s := []byte{1, 2, 3, 4, 5}
	a := [4]byte(s)
	p := (*[4]byte)(s)
	s[0] = 99
	p[1] = 88
	fmt.Fprintln(w, "array:", a)
	fmt.Fprintln(w, "through pointer:", *p)
	fmt.Fprintln(w, "slice:", s)
	// end::convert[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
