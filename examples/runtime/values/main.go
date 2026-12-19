package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

type label string
type entry struct {
	Name   string
	hidden int
}

// tag::states[]
func states() (invalid, typedNil, zero bool) {
	var p *entry
	a := reflect.ValueOf(nil)
	b := reflect.ValueOf(p)
	c := reflect.Zero(reflect.TypeFor[entry]())
	return !a.IsValid(), b.IsNil(), c.IsZero()
}

// end::states[]

// tag::update[]
func setName(dst any, name string) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return fmt.Errorf("need non-nil pointer")
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return fmt.Errorf("need struct")
	}
	field, ok := v.Type().FieldByName("Name")
	if !ok || len(field.Index) != 1 {
		return fmt.Errorf("need direct Name field")
	}
	f := v.Field(field.Index[0])
	if !f.IsValid() || !f.CanSet() || f.Kind() != reflect.String {
		return fmt.Errorf("need settable string Name")
	}
	f.SetString(name)
	return nil
}

// end::update[]

func run(w io.Writer) error {
	a, b, c := states()
	v := entry{Name: "oak"}
	if err := setName(&v, "leaf"); err != nil {
		return err
	}
	_, err := fmt.Fprintf(w, "invalid=%t typed-nil=%t zero=%t\nsame-kind=%t same-type=%t\nname=%s\n", a, b, c, reflect.TypeFor[label]().Kind() == reflect.String, reflect.TypeFor[label]() == reflect.TypeFor[string](), v.Name)
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
