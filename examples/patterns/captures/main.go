package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::participation[]
	re := regexp.MustCompile(
		"(?P<word>éz)(?P<digit>[0-9])?(?P<tail>!*)")
	input := "aéz"
	spans := re.FindStringSubmatchIndex(input)
	if spans == nil {
		return errors.New("no match")
	}
	values := re.FindStringSubmatch(input)
	for i, name := range re.SubexpNames() {
		fmt.Fprintf(w, "%d %-7q %-7s %q\n",
			i, name, fmt.Sprint(spans[2*i:2*i+2]), values[i])
	}
	// end::participation[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
