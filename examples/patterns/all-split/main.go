package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::progress[]
	for _, c := range []struct {
		pattern, input string
		n              int
	}{
		{"a*", "ab", -1},
		{"ana", "banana", -1},
		{"[0-9]+", "17, 42, 99", 2},
	} {
		re := regexp.MustCompile(c.pattern)
		fmt.Fprintf(w, "%-6s %-12q n=%-2d %v\n", c.pattern, c.input,
			c.n, re.FindAllStringIndex(c.input, c.n))
	}
	// end::progress[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
