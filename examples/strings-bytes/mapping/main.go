package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
)

// tag::map[]
func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

// end::map[]

// tag::repair[]
func repair(s []byte) []byte {
	return bytes.ToValidUTF8(s, []byte("?"))
}

// end::repair[]

// tag::special[]
func upper(s string) (string, string) {
	return strings.ToUpper(s),
		strings.ToUpperSpecial(unicode.TurkishCase, s)
}

// end::special[]

func run(w io.Writer) error {
	a, b := upper("i")
	_, err := fmt.Fprintf(w, "digits: %s\nrepair: %q\ncase: %s %s\n",
		digits("x3٣y"), repair([]byte("a\xff\xfeb\uFFFD")),
		a, b)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
