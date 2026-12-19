package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
)

type field struct{ Name, Value string }
type report struct {
	Name  string
	Count int8
}

type summary struct {
	Count int16
	Name  string
}

// tag::assign[]
func assign(v reflect.Value, x field) error {
	f := v.FieldByName(x.Name)
	if !f.IsValid() || !f.CanSet() {
		return fmt.Errorf("unknown field")
	}
	switch x.Name {
	case "Name":
		if x.Value == "" {
			return fmt.Errorf("empty name")
		}
		f.SetString(x.Value)
	case "Count":
		n, err := strconv.ParseInt(x.Value, 10, f.Type().Bits())
		if err != nil {
			return err
		}
		f.SetInt(n)
	default:
		return fmt.Errorf("unknown field")
	}
	return nil
}

// end::assign[]

// tag::admit[]
func admit(t reflect.Type, input []field) (reflect.Value, error) {
	if t != reflect.TypeFor[report]() &&
		t != reflect.TypeFor[summary]() {
		return reflect.Value{}, fmt.Errorf("unsupported schema")
	}
	v := reflect.New(t).Elem()
	seen := map[string]bool{}
	for _, x := range input {
		if seen[x.Name] {
			return reflect.Value{}, fmt.Errorf("duplicate field")
		}
		seen[x.Name] = true
		if err := assign(v, x); err != nil {
			return reflect.Value{}, err
		}
	}
	if len(seen) != 2 {
		return reflect.Value{}, fmt.Errorf("missing field")
	}
	return v, nil
}

// end::admit[]
func run(w io.Writer) error {
	t := reflect.TypeFor[report]()
	v, e := admit(t, []field{{"Name", "oak"}, {"Count", "7"}})
	if e != nil {
		return e
	}
	r := v.Interface().(report)
	bad, e := admit(t, []field{{"Name", "oak"}, {"Count", "128"}})
	_, err := fmt.Fprintf(w, "name=%s count=%d\nrejected=%t published=%t\n", r.Name, r.Count, e != nil, bad.IsValid())
	return err
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
