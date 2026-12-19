package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

// tag::offsets[]
func offsets(s string) (int, int, int) {
	return strings.IndexRune(s, '界'),
		strings.IndexRune(s, utf8.RuneError),
		strings.IndexFunc(s, unicode.IsDigit)
}

// end::offsets[]

// tag::comparison[]
func comparison(a, b []byte) (int, bool, bool) {
	return bytes.Compare(a, b), bytes.EqualFold(a, b),
		bytes.Equal(nil, []byte{})
}

// end::comparison[]

func run(w io.Writer) error {
	s := "é界\xff7"
	a, b, c := offsets(s)
	n, folded, empty := comparison([]byte("K"), []byte("k"))
	_, err := fmt.Fprintf(w,
		"offsets: %d %d %d\ncount: %d %d\ncompare: %d %t %t\n",
		a, b, c, strings.Count("aaaa", "aa"),
		strings.Count(s, ""), n, folded, empty)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
