package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::participation[]
func run(w io.Writer) error {
	re := regexp.MustCompile("^(?P<optional>a)?(?P<empty>b*)$")
	spans := re.FindStringSubmatchIndex("")
	if spans == nil {
		return fmt.Errorf("expected a match")
	}
	for i, name := range re.SubexpNames() {
		if _, err := fmt.Fprintf(w, "%d %q %v\n",
			i, name, spans[2*i:2*i+2]); err != nil {
			return err
		}
	}
	return nil
}

// end::participation[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
