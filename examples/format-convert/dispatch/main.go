package main

import (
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

func run(w io.Writer) error {
	for _, verb := range []string{"%v", "%#v", "%d", "%x", "%T"} {
		fmt.Fprintf(w, "%-3s "+verb+"\n", verb, reading(7))
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
