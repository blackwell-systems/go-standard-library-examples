package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::wrapping[]
	a, b := errors.New("write"), errors.New("close")
	for _, err := range []error{
		fmt.Errorf("operation: %w; cleanup: %w", a, b),
		fmt.Errorf("operation: %v; cleanup: %v", a, b),
	} {
		fmt.Fprintf(w, "%v | %t %t\n", err,
			errors.Is(err, a), errors.Is(err, b))
	}
	var none error
	err := fmt.Errorf("operation: %w", none)
	fmt.Fprintf(w, "%v | nil=%t\n", err, err == nil)
	// end::wrapping[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
