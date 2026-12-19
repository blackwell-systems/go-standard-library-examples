package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf16"
)

// tag::pair[]
func pair(r rune) (rune, rune, rune) {
	hi, lo := utf16.EncodeRune(r)
	return hi, lo, utf16.DecodeRune(hi, lo)
}

// end::pair[]

// tag::append-units[]
func appendScalar(dst []uint16, r rune) ([]uint16, bool) {
	if utf16.RuneLen(r) < 0 {
		return dst, false
	}
	return utf16.AppendRune(dst, r), true
}

// end::append-units[]

func run(w io.Writer) error {
	hi, lo, r := pair('\U0001f600')
	if _, err := fmt.Fprintf(w, "pair: %04x %04x -> %U\n", hi, lo, r); err != nil {
		return err
	}
	units := utf16.Encode([]rune("A\U0001f600"))
	if _, err := fmt.Fprintf(w, "units: %04x roundtrip: %U\n",
		units, utf16.Decode(units)); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "malformed: %U\n",
		utf16.Decode([]uint16{0xd800, 'A', 0xdc00}))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
