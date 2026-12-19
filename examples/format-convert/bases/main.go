package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
)

func run(w io.Writer) error {
	// tag::base[]
	for _, c := range []struct {
		text string
		base int
	}{
		{"0x1_f", 0}, {"1f", 16}, {"0x1f", 16},
		{"010", 0}, {"010", 10}, {"+12", 10}, {"200", 10},
	} {
		n, err := strconv.ParseInt(c.text, c.base, 8)
		fmt.Fprintf(w, "%-7q base %-2d %3d %v\n", c.text, c.base, n, err)
	}
	// end::base[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
