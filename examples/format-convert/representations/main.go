package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::verbs[]
	type point struct{ X, Y int }
	type pin struct {
		Name string
		At   point
		Tags []string
	}
	p := pin{Name: "old oak", At: point{2, 3}}
	for _, verb := range []string{"%v", "%+v", "%#v", "%T"} {
		fmt.Fprintf(w, verb+"\n", p)
	}
	// end::verbs[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
