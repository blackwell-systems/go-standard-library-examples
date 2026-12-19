package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::expansion[]
func run(w io.Writer) error {
	re := regexp.MustCompile("(?P<key>[a-z]+)=(\\d+)")
	input := "port=42"
	template := "${key}:$2"
	expanded := re.ReplaceAllString(input, template)
	literal := re.ReplaceAllLiteralString(input, template)
	_, err := fmt.Fprintf(w, "expanded=%q literal=%q\n",
		expanded, literal)
	return err
}

// end::expansion[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
