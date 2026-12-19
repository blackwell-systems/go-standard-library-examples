package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::persistent[]
func intThenRest(r io.Reader) (int, string, error) {
	var n int
	if _, err := fmt.Fscan(r, &n); err != nil {
		return 0, "", err
	}
	rest, err := io.ReadAll(r)
	return n, string(rest), err
}

// end::persistent[]

func run(w io.Writer) error {
	// tag::persistent-use[]
	plain := struct{ io.Reader }{strings.NewReader("42:body")}
	n, rest, err := intThenRest(plain)
	fmt.Fprintf(w, "plain    %d %q %v\n", n, rest, err)

	buffered := bufio.NewReader(strings.NewReader("42:body"))
	n, rest, err = intThenRest(buffered)
	fmt.Fprintf(w, "buffered %d %q %v\n", n, rest, err)
	// end::persistent-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
