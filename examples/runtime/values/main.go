package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::types[]
type label string

type entry struct {
	Name   string
	hidden int
}

// end::types[]

// tag::states[]
func describe(w io.Writer, name string, v reflect.Value) {
	if !v.IsValid() {
		fmt.Fprintf(w, "%s: kind=%v\n", name, v.Kind())
		return
	}
	fmt.Fprintf(w, "%s: type=%v kind=%v zero=%t\n",
		name, v.Type(), v.Kind(), v.IsZero())
}

func states(w io.Writer) {
	var p *entry
	describe(w, "nil interface", reflect.ValueOf(nil))
	describe(w, "nil pointer", reflect.ValueOf(p))
	describe(w, "zero struct", reflect.Zero(reflect.TypeFor[entry]()))
	describe(w, "defined string", reflect.ValueOf(label("oak")))
}

// end::states[]

func run(w io.Writer) error {
	states(w)
	// tag::identity[]
	a, b := reflect.TypeFor[label](), reflect.TypeFor[string]()
	fmt.Fprintf(w, "same kind=%t same type=%t\n",
		a.Kind() == b.Kind(), a == b)
	// end::identity[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
