package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
)

// tag::port[]
func parsePort(text string) (uint16, error) {
	n, err := strconv.ParseUint(text, 10, 16)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, errors.New("port must be nonzero")
	}
	return uint16(n), nil
}

// end::port[]

func run(w io.Writer) error {
	for _, text := range []string{"443", "65536", "-1", "0"} {
		n, err := parsePort(text)
		fmt.Fprintf(w, "%-7q %d %v\n", text, n, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
