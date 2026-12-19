package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::domain[]
type port uint16

func (p *port) Scan(s fmt.ScanState, verb rune) error {
	if verb != 'v' && verb != 'd' {
		return errors.New("unsupported port verb")
	}
	token, err := s.Token(true, nil)
	if err != nil {
		return err
	}
	if len(token) == 0 {
		return io.ErrUnexpectedEOF
	}
	n, err := strconv.ParseUint(string(token), 10, 16)
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("port must be nonzero")
	}
	*p = port(n)
	return nil
}

// end::domain[]

func run(w io.Writer) error {
	// tag::assignment[]
	p := port(80)
	for _, input := range []string{"443", "65536", "0", "8080,", ""} {
		_, err := fmt.Sscan(input, &p)
		fmt.Fprintf(w, "%-7q %d %v\n", input, p, err)
	}
	// end::assignment[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
