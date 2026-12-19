package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

func run(w io.Writer) error {
	// tag::selection[]
	first := regexp.MustCompile("a|ab")
	longest := first.Copy()
	longest.Longest()
	posix := regexp.MustCompilePOSIX("a|ab")
	fmt.Fprintf(w, "first=%q longest=%q posix=%q\n",
		first.FindString("ab"), longest.FindString("ab"),
		posix.FindString("ab"))

	records := "id=1\nid=2"
	fmt.Fprintf(w, "ordinary=%t posix=%t\n",
		regexp.MustCompile("^id=1$").MatchString(records),
		regexp.MustCompilePOSIX("^id=1$").MatchString(records))
	// end::selection[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
