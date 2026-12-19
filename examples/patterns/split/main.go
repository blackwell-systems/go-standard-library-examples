package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::split[]
	for _, c := range []struct {
		pattern, input string
		n              int
	}{
		{"[:,]", "a:b,c", 2},
		{"[:,]", "a:,b", -1},
		{"[:,]+", "a:,b", -1},
		{"[:,]", "a,b,", -1},
		{"", "éz", -1},
	} {
		re := regexp.MustCompile(c.pattern)
		fmt.Fprintf(w, "%-7q %-8q n=%-2d %q\n", c.pattern, c.input,
			c.n, re.Split(c.input, c.n))
	}
	// end::split[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
