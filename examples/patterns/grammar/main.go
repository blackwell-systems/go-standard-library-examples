package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::literal-pattern[]
func run(w io.Writer) error {
	input := "job=a+b"
	pattern := "^job=" + regexp.QuoteMeta("a+b") + "$"
	re, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}
	unicodeWord := regexp.MustCompile("^\\p{L}+$")
	asciiWord := regexp.MustCompile("^\\w+$")
	_, err = fmt.Fprintf(w, "literal=%t unicode=%t ascii=%t\n",
		re.MatchString(input), unicodeWord.MatchString("é"),
		asciiWord.MatchString("é"))
	return err
}

// end::literal-pattern[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
