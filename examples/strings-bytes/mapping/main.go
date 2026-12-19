package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

func run(w io.Writer) error {
	// tag::map[]
	const s = "x3\u0663y"
	unicodeDigits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
	asciiDigits := strings.Map(func(r rune) rune {
		if '0' <= r && r <= '9' {
			return r
		}
		return -1
	}, s)
	fmt.Fprintf(w, "Unicode: %+q\nASCII: %+q\n",
		unicodeDigits, asciiDigits)
	// end::map[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
