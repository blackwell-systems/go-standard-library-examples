package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// tag::partial[]
func partial(input string) (int, int, int, error) {
	a, b := 0, 99
	n, err := fmt.Sscan(input, &a, &b)
	return n, a, b, err
}

// end::partial[]

// tag::prefix[]
func prefix(input string) (int, error) {
	var n int
	_, err := fmt.Sscanf(input, "%d", &n)
	return n, err
}

// end::prefix[]

// tag::persistent[]
func records(r *bufio.Reader) (int, rune, error) {
	var n int
	if _, err := fmt.Fscan(r, &n); err != nil {
		return 0, 0, err
	}
	next, _, err := r.ReadRune()
	return n, next, err
}

// end::persistent[]

func run(w io.Writer) error {
	count, first, second, err := partial("7 nope")
	if _, e := fmt.Fprintf(w, "partial: %d %d %d failed=%t\n", count, first, second, err != nil); e != nil {
		return e
	}
	n, err := prefix("42tail")
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(w, "prefix: %d\n", n); err != nil {
		return err
	}
	n, next, err := records(bufio.NewReader(strings.NewReader("42:body")))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "persistent: %d next=%q\n", n, next)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
