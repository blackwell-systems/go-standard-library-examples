package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var errDestination = errors.New("destination full")

type limited struct {
	left int
	text strings.Builder
}

func (w *limited) Write(p []byte) (int, error) {
	n := min(len(p), w.left)
	// Builder.Write returns len(p) and a nil error.
	_, _ = w.text.Write(p[:n])
	w.left -= n
	if n < len(p) {
		return n, errDestination
	}
	return n, nil
}

// tag::priority[]
func priorities(s string) (string, string) {
	a := strings.NewReplacer("ab", "X", "a", "Y")
	b := strings.NewReplacer("a", "Y", "ab", "X")
	return a.Replace(s), b.Replace(s)
}

// end::priority[]

// tag::delivery[]
func deliver(w io.Writer, s string) (int, error) {
	r := strings.NewReplacer("ab", "XYZ")
	return r.WriteString(w, s)
}

// end::delivery[]

func run(w io.Writer) error {
	a, b := priorities("ab")
	dst := &limited{left: 2}
	n, failure := deliver(dst, "ab")
	_, err := fmt.Fprintf(w, "priority: %s %s\n"+
		"delivered: %d %q failed=%t\n",
		a, b, n, dst.text.String(), errors.Is(failure, errDestination))
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
