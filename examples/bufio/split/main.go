package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::fields[]
func fields(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexByte(data, '|'); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		if len(data) == 0 {
			return 0, []byte{}, bufio.ErrFinalToken
		}
		return len(data), data, bufio.ErrFinalToken
	}
	return 0, nil, nil
}

// end::fields[]

type chunk struct{ src io.Reader }

func (c chunk) Read(p []byte) (int, error) {
	return c.src.Read(p[:min(len(p), 2)])
}

// tag::scanFields[]
func scanFields(r io.Reader) error {
	s := bufio.NewScanner(r)
	s.Split(fields)
	for s.Scan() {
		fmt.Printf("field: %q\n", s.Text())
	}
	return s.Err()
}

// end::scanFields[]

func main() {
	if err := scanFields(chunk{strings.NewReader("red||blue|")}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
