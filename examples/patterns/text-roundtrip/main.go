package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::pattern-text[]
func run(w io.Writer) error {
	re := regexp.MustCompile("a|ab")
	re.Longest()
	data, err := re.MarshalText()
	if err != nil {
		return err
	}
	var decoded regexp.Regexp
	if err := decoded.UnmarshalText(data); err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "pattern=%q before=%q after=%q\n",
		data, re.FindString("ab"), decoded.FindString("ab"))
	return err
}

// end::pattern-text[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
