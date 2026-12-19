package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// tag::drain[]
func drain(w io.Writer, p []byte, final bool) ([]byte, error) {
	for len(p) > 0 && (final || utf8.FullRune(p)) {
		r, n := utf8.DecodeRune(p)
		_, err := fmt.Fprintf(w, "%U: % x\n", r, p[:n])
		if err != nil {
			return p, err
		}
		p = p[n:]
	}
	return p, nil
}

// end::drain[]

// tag::stream[]
func decodeStream(w io.Writer, r io.Reader) error {
	var chunk [2]byte
	var carry [utf8.UTFMax + len(chunk) - 1]byte
	p := carry[:0]
	for empty := 0; ; {
		n, readErr := r.Read(chunk[:])
		p = append(p, chunk[:n]...)
		rest, err := drain(w, p, readErr == io.EOF)
		if err != nil {
			return err
		}
		p = carry[:copy(carry[:], rest)]
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
		if n == 0 {
			empty++
			if empty == 100 {
				return io.ErrNoProgress
			}
		} else {
			empty = 0
		}
	}
}

// end::stream[]

func run(w io.Writer) error {
	return decodeStream(w, strings.NewReader("A\u20ac\xe2\x82"))
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
