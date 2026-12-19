package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::types[]
type Header struct {
	Name string `wire:"name"`
	Note string `wire:""`
}

type Record struct {
	*Header
	Count int
}

// end::types[]

// tag::list[]
func list(w io.Writer, t reflect.Type) {
	for f := range t.Fields() {
		fmt.Fprintf(w, "declared %s at %v embedded=%t\n",
			f.Name, f.Index, f.Anonymous)
	}
	for _, f := range reflect.VisibleFields(t) {
		wire, ok := f.Tag.Lookup("wire")
		fmt.Fprintf(w, "visible %s at %v tag=%q present=%t\n",
			f.Name, f.Index, wire, ok)
	}
}

// end::list[]

// tag::field[]
func readName(r Record) (string, error) {
	v := reflect.ValueOf(r)
	f, ok := v.Type().FieldByName("Name")
	if !ok {
		return "", errors.New("no field Name")
	}
	x, err := v.FieldByIndexErr(f.Index)
	if err != nil {
		return "", err
	}
	return x.String(), nil
}

// end::field[]

func run(w io.Writer) error {
	// tag::use[]
	list(w, reflect.TypeFor[Record]())
	name, err := readName(Record{Header: &Header{Name: "oak"}})
	fmt.Fprintf(w, "with header: name=%q error=%t\n", name, err != nil)
	name, err = readName(Record{})
	fmt.Fprintf(w, "nil header: name=%q error=%t\n", name, err != nil)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
