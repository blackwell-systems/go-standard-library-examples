package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

type column struct {
	index int
	name  string
}
type descriptor struct {
	typ     reflect.Type
	columns []column
}
type attribute struct{ Name, Value string }

// tag::compile[]
func compile(t reflect.Type) (descriptor, error) {
	if t == nil || t.Kind() != reflect.Struct {
		return descriptor{}, errors.New("need struct type")
	}
	d := descriptor{typ: t}
	seen := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, ok := f.Tag.Lookup("audit")
		if !ok || name == "-" {
			continue
		}
		if name == "" || seen[name] || !f.IsExported() ||
			f.Anonymous || f.Type.Kind() != reflect.String {
			return descriptor{}, errors.New("invalid audit field")
		}
		seen[name] = true
		d.columns = append(d.columns, column{i, name})
	}
	return d, nil
}

// end::compile[]

func (d descriptor) project(x any) ([]attribute, error) {
	v := reflect.ValueOf(x)
	if !v.IsValid() || d.typ == nil || v.Type() != d.typ {
		return nil, errors.New("wrong value type")
	}
	out := make([]attribute, 0, len(d.columns))
	for _, c := range d.columns {
		f := v.Field(c.index)
		out = append(out, attribute{c.name, f.String()})
	}
	return out, nil
}

// tag::request[]
type tenant string
type request struct {
	Tenant   tenant `audit:"tenant"`
	Action   string `audit:"action"`
	Token    string
	Password string `audit:"-"`
}

// end::request[]

func run(w io.Writer) error {
	// tag::use[]
	d, err := compile(reflect.TypeFor[request]())
	if err != nil {
		return err
	}
	for _, r := range []request{
		{Tenant: "oak", Action: "read", Token: "secret"},
		{Tenant: "leaf", Action: "write", Password: "secret"},
	} {
		attributes, err := d.project(r)
		fmt.Fprintln(w, attributes, err)
	}
	_, err = d.project(struct{ Tenant, Action string }{})
	fmt.Fprintln(w, "other type:", err)
	// end::use[]
	return nil
}

func main() {
	if e := run(os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
