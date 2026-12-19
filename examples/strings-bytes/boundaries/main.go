package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::last-cut[]
func lastCut(s string) (string, string, bool) {
	return strings.CutLast(s, "=")
}

// end::last-cut[]

// tag::ownership[]
func ownership(s []byte) (view, independent []byte) {
	_, tail, found := bytes.CutLast(s, []byte("="))
	if !found {
		return nil, nil
	}
	return tail, bytes.Clone(tail)
}

// end::ownership[]

// tag::trim[]
func strip(s string) (string, string) {
	return strings.TrimLeft(s, "id:"),
		strings.TrimPrefix(s, "id:")
}

// end::trim[]

func run(w io.Writer) error {
	a, b, ok := lastCut("a=b=c")
	if _, err := fmt.Fprintf(w, "last: %q %q %t\n", a, b, ok); err != nil {
		return err
	}
	s := []byte("a=b=c")
	view, independent := ownership(s)
	view[0] = 'C'
	set, prefix := strip("id:did")
	_, err := fmt.Fprintf(w, "source: %s copy: %s\ntrim: %q %q\n",
		s, independent, set, prefix)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
