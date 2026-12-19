package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::dispatch[]
type reading int

func (r reading) String() string {
	return fmt.Sprintf("reading=%d", int(r))
}
func (r reading) GoString() string {
	return fmt.Sprintf("reading(%d)", int(r))
}
func (r reading) Error() string {
	return fmt.Sprintf("error=%d", int(r))
}

// end::dispatch[]

// tag::formatter[]
type traced reading

func (r traced) Format(s fmt.State, verb rune) {
	width, hasWidth := s.Width()
	prec, hasPrec := s.Precision()
	fmt.Fprintf(s, "%s value=%d width=%d/%t precision=%d/%t plus=%t",
		fmt.FormatString(s, verb), int(r), width, hasWidth,
		prec, hasPrec, s.Flag('+'))
}

// end::formatter[]

// tag::wrapping[]
func wrap(a, b error) error {
	return fmt.Errorf("operation: %w; cleanup: %w", a, b)
}

// end::wrapping[]

func run(w io.Writer) error {
	r := reading(7)
	if _, err := fmt.Fprintf(w, "%v | %#v | %d | %T\n", r, r, r, r); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%+8.2v\n", traced(r)); err != nil {
		return err
	}
	a, b := errors.New("write"), errors.New("close")
	err := wrap(a, b)
	_, e := fmt.Fprintf(w, "%s: %t %t\n", err, errors.Is(err, a), errors.Is(err, b))
	return e
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
