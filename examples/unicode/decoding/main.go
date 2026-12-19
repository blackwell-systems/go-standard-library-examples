package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

// tag::forward[]
func scan(w io.Writer, s string) error {
	for offset := 0; offset < len(s); {
		r, n := utf8.DecodeRuneInString(s[offset:])
		_, err := fmt.Fprintf(w, "%d: %U width=%d\n",
			offset, r, n)
		if err != nil {
			return err
		}
		offset += n
	}
	return nil
}

// end::forward[]

// tag::reverse[]
func last(s string) (int, rune, int) {
	r, n := utf8.DecodeLastRuneInString(s)
	return len(s) - n, r, n
}

// end::reverse[]

func run(w io.Writer) error {
	s := "A\uFFFD\xff\u20ac"
	if err := scan(w, s); err != nil {
		return err
	}
	at, r, n := last(s)
	_, err := fmt.Fprintf(w, "last: %d %U width=%d valid=%t count=%d\n",
		at, r, n, utf8.ValidString(s), utf8.RuneCountInString(s))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
