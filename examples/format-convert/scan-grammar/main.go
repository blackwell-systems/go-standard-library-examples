package main

import (
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::prefix[]
	for _, c := range []struct{ input, format string }{
		{"12 34", "%d %d"},
		{"12, 34", "%d,%d"},
		{"12 ,34", "%d,%d"},
		{"1234", "%2d%d"},
		{"12\n34", "%d %d"},
		{"0x1f 010", "%v %v"},
		{"0x1f 010", "%d %d"},
		{"12 34tail", "%d %d"},
	} {
		var a, b int
		n, err := fmt.Sscanf(c.input, c.format, &a, &b)
		fmt.Fprintf(w, "%-11q %-7q %v %v\n",
			c.input, c.format, []int{a, b}[:n], err)
	}
	// end::prefix[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
