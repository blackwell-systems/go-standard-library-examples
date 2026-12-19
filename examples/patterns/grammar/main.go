package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::literal-pattern[]
	literal := "^job=" + regexp.QuoteMeta("a+b") + "$"
	for _, c := range []struct{ pattern, input string }{
		{"^job=a+b$", "job=a+b"},
		{literal, "job=a+b"},
		{"^ready|done$", "ready or not"},
		{"^(?:ready|done)$", "ready or not"},
		{`^\w+$`, "\u00e9"},
		{`^\p{L}+$`, "\u00e9"},
		{`^\p{L}+$`, "e\u0301"},
		{`(?i)^[a-z]+$`, "\u212a"},
	} {
		re, err := regexp.Compile(c.pattern)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%-17s %+-15q %t\n", c.pattern,
			c.input, re.MatchString(c.input))
	}
	// end::literal-pattern[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
