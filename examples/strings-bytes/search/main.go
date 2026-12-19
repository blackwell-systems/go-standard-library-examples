package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

func run(w io.Writer) error {
	// tag::offsets[]
	const s = "é界\xff7"
	fmt.Fprintln(w, "bytes:", len(s))
	fmt.Fprintln(w, "rune:", strings.IndexRune(s, '界'))
	fmt.Fprintln(w, "any:", strings.IndexAny(s, "7é"))
	fmt.Fprintln(w, "literal:", strings.Index(s, "7é"))
	fmt.Fprintln(w, "digit:", strings.IndexFunc(s, unicode.IsDigit))
	fmt.Fprintln(w, "invalid:", strings.IndexRune(s, utf8.RuneError))
	fmt.Fprintln(w, "byte A9:", strings.IndexByte(s, 0xa9))
	fmt.Fprintln(w, "empty:", strings.Count(s, ""))
	fmt.Fprintln(w, "overlap:", strings.Count("aaaa", "aa"))
	// end::offsets[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
