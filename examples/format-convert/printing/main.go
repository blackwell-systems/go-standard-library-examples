package main

import (
	"fmt"
	"io"
	"os"
)

// tag::families[]
func families(w io.Writer) error {
	plain := fmt.Sprint("count", 3, 4)
	line := fmt.Sprintln("count", 3, 4)
	formatted := fmt.Sprintf("count=%02d", 3)
	_, err := fmt.Fprintf(w, "%q %q %q\n", plain, line, formatted)
	return err
}

// end::families[]

// tag::append-output[]
func appendRecord(dst []byte, n int) []byte {
	return fmt.Appendf(dst, " count=%d\n", n)
}

// end::append-output[]

func run(w io.Writer) error {
	if err := families(w); err != nil {
		return err
	}
	_, err := w.Write(appendRecord([]byte("event"), 7))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
