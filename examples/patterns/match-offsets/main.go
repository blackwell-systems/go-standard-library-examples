package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::byte-spans[]
func run(w io.Writer) error {
	input := "aéz"
	re := regexp.MustCompile("\\p{L}+")
	span := re.FindStringIndex(input)
	if span == nil {
		return fmt.Errorf("expected a word")
	}
	empty := regexp.MustCompile("^$").FindStringIndex("")
	missing := re.FindStringIndex("42")
	_, err := fmt.Fprintf(w, "word=%q span=%v empty=%v missing=%t\n",
		input[span[0]:span[1]], span, empty, missing == nil)
	return err
}

// end::byte-spans[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
