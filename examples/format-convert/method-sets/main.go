package main

import (
	"fmt"
	"io"
	"os"
)

// tag::types[]
type celsius int

func (c celsius) String() string {
	return fmt.Sprintf("%d°C", int(c))
}

type gauge struct{ level int }

func (g *gauge) String() string {
	return fmt.Sprintf("gauge %d", g.level)
}

type broken struct{}

func (broken) String() string { panic("no reading") }

type sample struct{ Shown, hidden celsius }

// end::types[]

func run(w io.Writer) error {
	// tag::use[]
	fmt.Fprintln(w, gauge{3})
	fmt.Fprintln(w, &gauge{3})
	fmt.Fprintln(w, (*gauge)(nil))
	fmt.Fprintln(w, broken{})
	fmt.Fprintf(w, "%+v\n", sample{5, 5})
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
