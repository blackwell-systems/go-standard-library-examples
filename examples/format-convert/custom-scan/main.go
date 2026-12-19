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

// tag::assignment[]
func scanPort(input string, p *port) (int, error) {
	return fmt.Sscan(input, p)
}

// end::assignment[]

func run(w io.Writer) error {
	p := port(80)
	for _, input := range []string{"443", "65536", "0", "bad"} {
		n, err := scanPort(input, &p)
		if _, e := fmt.Fprintf(w, "%q: assigned=%d port=%d failed=%t\n", input, n, p, err != nil); e != nil {
			return e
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
