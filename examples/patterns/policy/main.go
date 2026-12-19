package main

import (
	"fmt"
	"io"
	"os"
	"regexp"
)

// tag::selection[]
func run(w io.Writer) error {
	first := regexp.MustCompile("a|ab")
	longest := first.Copy()
	longest.Longest()
	posix := regexp.MustCompilePOSIX("a|ab")
	_, err := fmt.Fprintf(w, "first=%q longest=%q posix=%q\n",
		first.FindString("ab"), longest.FindString("ab"),
		posix.FindString("ab"))
	return err
}

// end::selection[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
