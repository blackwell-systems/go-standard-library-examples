package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::partial[]
	for _, input := range []string{"7 8", "7 nope", "7", ""} {
		a, b := 0, 99
		n, err := fmt.Sscan(input, &a, &b)
		fmt.Fprintf(w, "%-8q n=%d a=%d b=%d err=%v\n",
			input, n, a, b, err)
	}
	// end::partial[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
