package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var errFull = errors.New("destination full")

// tag::limited[]
type limited struct {
	left int
	got  []byte
}

func (l *limited) Write(p []byte) (int, error) {
	n := min(len(p), l.left)
	l.got = append(l.got, p[:n]...)
	l.left -= n
	if n < len(p) {
		return n, errFull
	}
	return n, nil
}

// end::limited[]

func run(w io.Writer) error {
	// tag::priority[]
	abFirst := strings.NewReplacer("ab", "X", "a", "Y")
	aFirst := strings.NewReplacer("a", "Y", "ab", "X")
	fmt.Fprintln(w, "priority:", abFirst.Replace("ab"),
		aFirst.Replace("ab"))

	swap := strings.NewReplacer("a", "b", "b", "a")
	chained := strings.ReplaceAll("ab", "a", "b")
	chained = strings.ReplaceAll(chained, "b", "a")
	fmt.Fprintln(w, "swap:", swap.Replace("ab"), "chained:", chained)
	// end::priority[]

	// tag::delivery[]
	dst := &limited{left: 2}
	r := strings.NewReplacer("ab", "XYZ")
	n, err := r.WriteString(dst, "ab")
	fmt.Fprintf(w, "written: %d %q error: %v\n", n, dst.got, err)
	// end::delivery[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
