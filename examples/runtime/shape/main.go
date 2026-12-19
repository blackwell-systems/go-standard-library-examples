package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

type Header struct {
	Name   string `wire:"name"`
	Hidden string `wire:""`
}
type Record struct {
	*Header
	Count int
}

func (Record) Read() string { return "record" }
func (*Record) Write()      {}

// tag::field[]
func readName(r Record) (string, error) {
	v := reflect.ValueOf(r)
	f, ok := v.Type().FieldByName("Name")
	if !ok {
		return "", fmt.Errorf("missing name")
	}
	x, err := v.FieldByIndexErr(f.Index)
	if err != nil {
		return "", err
	}
	return x.String(), nil
}

// end::field[]

func run(w io.Writer) error {
	t := reflect.TypeFor[Record]()
	f, _ := t.FieldByName("Name")
	name, err := readName(Record{Header: &Header{Name: "oak"}})
	if err != nil {
		return err
	}
	_, nilErr := readName(Record{})
	_, err = fmt.Fprintf(w, "direct=%d visible=%d promoted=%d\nname=%s tag=%s nil-error=%t\nvalue-methods=%d pointer-methods=%d\n", t.NumField(), len(reflect.VisibleFields(t)), len(f.Index), name, f.Tag.Get("wire"), nilErr != nil, t.NumMethod(), reflect.PointerTo(t).NumMethod())
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
