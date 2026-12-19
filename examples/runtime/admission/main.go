package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
)

// tag::schema[]
type field struct{ Name, Value string }

type report struct {
	Name  string
	Count int8
}

type summary struct {
	Count int16
	Name  string
}

// end::schema[]

// tag::assign[]
func assign(v reflect.Value, x field) error {
	switch x.Name {
	case "Name":
		if x.Value == "" {
			return errors.New("empty name")
		}
		v.FieldByName("Name").SetString(x.Value)
	case "Count":
		f := v.FieldByName("Count")
		n, err := strconv.ParseInt(x.Value, 10, f.Type().Bits())
		if err != nil {
			return err
		}
		f.SetInt(n)
	default:
		return fmt.Errorf("unknown field %q", x.Name)
	}
	return nil
}

// end::assign[]

// tag::admit[]
func admit(t reflect.Type, input []field) (any, error) {
	if t != reflect.TypeFor[report]() &&
		t != reflect.TypeFor[summary]() {
		return nil, errors.New("unsupported type")
	}
	v := reflect.New(t).Elem()
	seen := map[string]bool{}
	for _, x := range input {
		if seen[x.Name] {
			return nil, fmt.Errorf("duplicate field %q", x.Name)
		}
		if err := assign(v, x); err != nil {
			return nil, err
		}
		seen[x.Name] = true
	}
	if len(seen) != 2 {
		return nil, errors.New("missing field")
	}
	return v.Interface(), nil
}

// end::admit[]

func run(w io.Writer) error {
	input := []field{{"Name", "oak"}, {"Count", "128"}}
	for _, t := range []reflect.Type{
		reflect.TypeFor[report](),
		reflect.TypeFor[summary](),
		reflect.TypeFor[struct {
			Count int16
			Name  string
		}](),
	} {
		result, err := admit(t, input)
		fmt.Fprintf(w, "%+v, %v\n", result, err)
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
