package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf16"
)

// tag::append-units[]
func appendScalar(dst []uint16, r rune) ([]uint16, bool) {
	if utf16.RuneLen(r) < 0 {
		return dst, false
	}
	return utf16.AppendRune(dst, r), true
}

// end::append-units[]

func run(w io.Writer) error {
	// tag::sequence[]
	units := utf16.Encode([]rune("A\U0001f600"))
	fmt.Fprintf(w, "%04X -> %U\n", units, utf16.Decode(units))

	units, ok := appendScalar(units, 0xd800)
	fmt.Fprintf(w, "append U+D800: %t, %d units\n", ok, len(units))

	broken := []uint16{0xd83d, 'A', 0xde00}
	fmt.Fprintf(w, "%04X -> %U\n", broken, utf16.Decode(broken))
	// end::sequence[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
