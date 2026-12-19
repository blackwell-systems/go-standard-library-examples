package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"unicode/utf8"
)

func run(w io.Writer) error {
	// tag::validate[]
	for _, s := range []string{
		"",
		"\uFFFD",       // encoded replacement character
		"\uFFFF",       // noncharacter
		"\xe2\x82",     // truncated
		"\xc0\x80",     // overlong
		"\xed\xa0\x80", // surrogate D800
	} {
		fmt.Fprintf(w, "%-15s valid=%t count=%d\n",
			strconv.QuoteToASCII(s), utf8.ValidString(s),
			utf8.RuneCountInString(s))
	}
	// end::validate[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
