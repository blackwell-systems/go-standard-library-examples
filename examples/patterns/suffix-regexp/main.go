package main

import (
	"fmt"
	"index/suffixarray"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::literal-indexed[]
	for _, c := range []struct {
		pattern, source string
		n               int
		longest         bool
	}{
		{"ana", "banana", -1, false},
		{"ana", "banana", 1, false},
		{"a|ab", "ab", -1, true},
		{"^a$", "banana", -1, false},
		{"ab|ac", "ad ac", -1, false},
	} {
		re := regexp.MustCompile(c.pattern)
		if c.longest {
			re.Longest()
		}
		source := []byte(c.source)
		index := suffixarray.New(source)
		fmt.Fprintf(w, "%-5s %-8q n=%-2d direct=%v indexed=%v\n",
			c.pattern, c.source, c.n, re.FindAllIndex(source, c.n),
			index.FindAllIndex(re, c.n))
	}
	// end::literal-indexed[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
