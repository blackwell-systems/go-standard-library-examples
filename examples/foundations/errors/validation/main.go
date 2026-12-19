package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::contract[]
var ErrInvalid = errors.New("invalid input")

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return e.Field + ": " + e.Err.Error()
}

func (e *FieldError) Unwrap() error { return e.Err }

func loadPort(port int) error {
	if port < 1 || port > 65535 {
		cause := &FieldError{Field: "port", Err: ErrInvalid}
		return fmt.Errorf("load config: %w", cause)
	}
	return nil
}

// end::contract[]

// tag::inspect[]
func report(w io.Writer, err error) error {
	if err == nil {
		return nil
	}
	if _, e := fmt.Fprintln(w, err); e != nil {
		return e
	}
	if errors.Is(err, ErrInvalid) {
		if _, e := fmt.Fprintln(w, "category: invalid"); e != nil {
			return e
		}
	}
	field, ok := errors.AsType[*FieldError](err)
	if ok && field != nil {
		_, e := fmt.Fprintln(w, "field:", field.Field)
		return e
	}
	return nil
}

// end::inspect[]

func main() {
	for _, result := range []error{
		loadPort(0), ErrInvalid, io.ErrUnexpectedEOF, loadPort(443),
	} {
		if err := report(os.Stdout, result); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
