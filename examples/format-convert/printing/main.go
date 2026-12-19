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

// tag::directives[]
func directives() string {
	return fmt.Sprintf("%[2]s:%04[1]d |%5.2s|", 7, "café")
}

// end::directives[]

// tag::dynamic[]
func dynamic() string {
	return fmt.Sprintf("%[3]*.[2]*[1]f", 12.0, 2, 6)
}

// end::dynamic[]

// tag::append-output[]
func appendRecord(dst []byte, n int) []byte {
	return fmt.Appendf(dst, " count=%d\n", n)
}

// end::append-output[]

// tag::diagnostic[]
func diagnostic(format string, operand any) string {
	return fmt.Sprintf(format, operand)
}

// end::diagnostic[]

func run(w io.Writer) error {
	if err := families(w); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "%s\n|%s|\n%s%s\n",
		directives(), dynamic(), appendRecord([]byte("event"), 7),
		diagnostic("%d %s", 1))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
