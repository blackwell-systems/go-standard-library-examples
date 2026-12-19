package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::update[]
type entry struct {
	Name   string
	hidden int
}

func setName(dst any, name string) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return errors.New("need a non-nil pointer")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return errors.New("need a pointer to a struct")
	}
	field, ok := v.Type().FieldByName("Name")
	if !ok || len(field.Index) != 1 {
		return errors.New("need a field Name of its own")
	}
	f := v.Field(field.Index[0])
	if !f.CanSet() || f.Kind() != reflect.String {
		return errors.New("need a settable string")
	}
	f.SetString(name)
	return nil
}

// end::update[]

func run(w io.Writer) error {
	// tag::use[]
	e := entry{Name: "oak"}
	fmt.Fprintf(w, "copy: %v\n", setName(e, "elm"))
	fmt.Fprintf(w, "pointer: %v\n", setName(&e, "elm"))
	fmt.Fprintf(w, "entry: %+v\n", e)

	hidden := reflect.ValueOf(&e).Elem().FieldByName("hidden")
	fmt.Fprintf(w, "hidden: CanAddr=%t CanSet=%t CanInterface=%t\n",
		hidden.CanAddr(), hidden.CanSet(), hidden.CanInterface())

	name := reflect.ValueOf(e).FieldByName("Name")
	s, ok := reflect.TypeAssert[string](name)
	fmt.Fprintf(w, "field of a copy: CanSet=%t value=%q %t\n",
		name.CanSet(), s, ok)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
