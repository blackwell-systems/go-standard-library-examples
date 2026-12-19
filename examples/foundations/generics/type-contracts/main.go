package main

import (
	"fmt"
	"io"
	"os"
	"slices"
)

// tag::contracts[]
type Labels []string

type Namer interface {
	Name() string
}

type Named interface {
	Name() string
}

type record struct {
	name string
}

func (r *record) Name() string { return r.name }

var _ Namer = (*record)(nil)

// end::contracts[]

// tag::use[]
func run(w io.Writer) error {
	var n Namer = &record{name: "alpha"}
	var sameContract Named = n
	labels := Labels{"alpha", "beta"}
	copyOf := slices.Clone(labels)
	copyOf[0] = "gamma"
	_, err := fmt.Fprintf(w, "name: %s (%T)\n"+
		"original: %v, clone: %v (%T)\n",
		sameContract.Name(), sameContract, labels, copyOf, copyOf)
	return err
}

// end::use[]

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
