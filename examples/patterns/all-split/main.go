package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::progress[]
func run(w io.Writer) error {
	re := regexp.MustCompile("a*")
	spans := re.FindAllStringIndex("ab", -1)
	sep := regexp.MustCompile("[:,]")
	_, err := fmt.Fprintf(w, "spans=%v split=%q\n",
		spans, sep.Split("a:b,c", 2))
	return err
}

// end::progress[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
