package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func run(w io.Writer) error {
	// tag::split[]
	show := func(name string, fields []string) {
		fmt.Fprintf(w, "%-12s%d %+q\n", name, len(fields), fields)
	}
	show("Split", strings.Split("a,b,c", ","))
	show("SplitAfter", strings.SplitAfter("a,b,c", ","))
	show("SplitN", strings.SplitN("a,b,c", ",", 2))
	show("SplitAfterN", strings.SplitAfterN("a,b,c", ",", 2))
	show("ends", strings.Split(",a,", ","))
	show("no input", strings.Split("", ","))
	show("runes", strings.Split("\u00e9\xffb", ""))
	show("spaces", strings.Split(" go  fmt", " "))
	show("Fields", strings.Fields(" go  fmt"))
	// end::split[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
