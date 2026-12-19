package main

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

// tag::encode[]
func encode(r rune) []byte {
	var p [utf8.UTFMax]byte
	n := utf8.EncodeRune(p[:], r)
	return p[:n]
}

// end::encode[]

// tag::append[]
func appendScalar(dst []byte, r rune) ([]byte, bool) {
	if !utf8.ValidRune(r) {
		return dst, false
	}
	return utf8.AppendRune(dst, r), true
}

// end::append[]

func run(w io.Writer) error {
	for _, r := range []rune{0x7f, 0x80, 0x7ff, 0x800, 0xffff,
		0x10000, 0x10ffff, 0xd800} {
		if _, err := fmt.Fprintf(w, "%U valid=%t len=%d bytes=% x\n",
			r, utf8.ValidRune(r), utf8.RuneLen(r), encode(r)); err != nil {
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
