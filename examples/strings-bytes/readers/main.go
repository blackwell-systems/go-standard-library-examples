package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::offset[]
func independent(r *strings.Reader) (string, byte, int, error) {
	var p [2]byte
	if _, err := r.ReadAt(p[:], 2); err != nil {
		return "", 0, 0, err
	}
	b, err := r.ReadByte()
	return string(p[:]), b, r.Len(), err
}

// end::offset[]

// tag::mutable[]
func mutable(s []byte) (byte, error) {
	r := bytes.NewReader(s)
	s[0] = 'X'
	return r.ReadByte()
}

// end::mutable[]

func run(w io.Writer) error {
	r := strings.NewReader("abcd")
	p, b, remaining, err := independent(r)
	if err != nil {
		return err
	}
	m, err := mutable([]byte("abc"))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "at: %s next: %c remaining: %d size: %d\n"+
		"mutable: %c\n", p, b, remaining, r.Size(), m)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
