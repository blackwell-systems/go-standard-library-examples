package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::methods[]
type Counter struct{ n int }

func (c Counter) Read() int   { return c.n }
func (c *Counter) Add(by int) { c.n += by }

func list(w io.Writer, t reflect.Type) {
	for m := range t.Methods() {
		fmt.Fprintf(w, "%v has %s: %v\n", t, m.Name, m.Type)
	}
}

// end::methods[]

func run(w io.Writer) error {
	// tag::use[]
	list(w, reflect.TypeFor[Counter]())
	list(w, reflect.TypeFor[*Counter]())
	list(w, reflect.TypeFor[fmt.Stringer]())

	c := &Counter{n: 3}
	add := reflect.ValueOf(c).MethodByName("Add")
	read := reflect.ValueOf(*c).MethodByName("Read")
	fmt.Fprintf(w, "bound: %v and %v\n", add.Type(), read.Type())

	add.Call([]reflect.Value{reflect.ValueOf(4)})
	fmt.Fprintf(w, "counter=%d read=%d\n", c.n, read.Call(nil)[0].Int())
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
