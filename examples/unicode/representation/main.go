package main

import (
	"fmt"
	"io"
	"os"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// tag::measure[]
func measures(s string) (int, int, int) {
	return len(s), utf8.RuneCountInString(s),
		len(utf16.Encode([]rune(s)))
}

// end::measure[]

func run(w io.Writer) error {
	if _, err := fmt.Fprintf(w, "Unicode %s\n", unicode.Version); err != nil {
		return err
	}
	for _, s := range []string{"\u00e9", "e\u0301", "\U0001f600"} {
		b, r, u := measures(s)
		if _, err := fmt.Fprintf(w, "% x: bytes=%d runes=%d units=%d\n",
			s, b, r, u); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
