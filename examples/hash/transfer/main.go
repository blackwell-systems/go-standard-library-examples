package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strings"
)

// tag::admit[]
func admit(r io.Reader, limit int64) ([]byte, uint32, error) {
	if limit < 0 || limit > 1<<20 {
		return nil, 0, errors.New("invalid limit")
	}
	var staged bytes.Buffer
	h := crc32.NewIEEE()
	n, err := io.Copy(io.MultiWriter(&staged, h),
		io.LimitReader(r, limit+1))
	if err != nil {
		return nil, 0, err
	}
	if n > limit {
		return nil, 0, errors.New("input too large")
	}
	return staged.Bytes(), h.Sum32(), nil
}

// end::admit[]

// tag::interrupted[]
type interrupted struct{}

func (interrupted) Read(p []byte) (int, error) {
	return copy(p, "123"), errors.New("connection lost")
}

// end::interrupted[]

func run(w io.Writer) error {
	// tag::use[]
	show := func(name string, r io.Reader) {
		data, sum, err := admit(r, 9)
		fmt.Fprintf(w, "%s: %q %08x %v\n", name, data, sum, err)
	}
	show("nine bytes", strings.NewReader("123456789"))
	show("ten bytes", strings.NewReader("1234567890"))
	show("cut off", interrupted{})
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
