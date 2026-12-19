package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::comparison[]
	pairs := [][2]string{
		{"Go", "go"},
		{"\u03c2", "\u03a3"}, // final sigma and capital sigma
		{"\u00e9", "e\u0301"},
		{"\xff", "\xfe"},
	}
	for _, p := range pairs {
		a, b := p[0], p[1]
		fmt.Fprintf(w, "%+q %+q: compare=%d lower=%t fold=%t\n",
			a, b, strings.Compare(a, b),
			strings.ToLower(a) == strings.ToLower(b),
			strings.EqualFold(a, b))
	}
	fmt.Fprintln(w, "nil equals empty:", bytes.Equal(nil, []byte{}))
	// end::comparison[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
