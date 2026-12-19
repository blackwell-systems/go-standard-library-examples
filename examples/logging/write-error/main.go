package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

// tag::writer[]
var errFull = errors.New("destination full")

// shortWriter keeps two bytes of each write and then fails.
type shortWriter struct{ kept []byte }

func (s *shortWriter) Write(p []byte) (int, error) {
	n := min(2, len(p))
	s.kept = append(s.kept, p[:n]...)
	return n, errFull
}

// end::writer[]

func run(w io.Writer) error {
	// tag::output-error[]
	var dst shortWriter
	l := log.New(&dst, "", 0)
	err := l.Output(1, "oak")
	fmt.Fprintln(w, "Output:", err)
	l.Print("elm") // no error result
	fmt.Fprintf(w, "kept: %q\n", dst.kept)
	// end::output-error[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
