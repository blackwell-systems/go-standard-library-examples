package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
)

// tag::entries[]
func entries(m reflect.Value) []string {
	var out []string
	for it := m.MapRange(); it.Next(); {
		out = append(out, fmt.Sprintf("%v=%v", it.Key(), it.Value()))
	}
	slices.Sort(out)
	return out
}

// end::entries[]

func run(w io.Writer) error {
	// tag::slice[]
	s := []int{3, 5}
	v := reflect.ValueOf(&s).Elem()
	longer := reflect.Append(v, reflect.ValueOf(7))
	fmt.Fprintf(w, "append: variable=%v result=%v\n", s, longer)

	v.Set(longer)
	reflect.Swapper(s)(0, 2)
	fmt.Fprintf(w, "set and swap: variable=%v\n", s)

	v.SetLen(2)
	v.Index(0).SetInt(9)
	fmt.Fprintf(w, "shorten: variable=%v result=%v\n", s, longer)

	v.Clear()
	fmt.Fprintf(w, "clear: variable=%v result=%v\n", s, longer)
	// end::slice[]

	// tag::map[]
	m := reflect.ValueOf(map[string]int{"elm": 0, "oak": 3})
	for _, name := range []string{"elm", "ash"} {
		x := m.MapIndex(reflect.ValueOf(name))
		fmt.Fprintf(w, "%s present=%t\n", name, x.IsValid())
	}
	m.SetMapIndex(reflect.ValueOf("ash"), reflect.ValueOf(7))
	m.SetMapIndex(reflect.ValueOf("oak"), reflect.Value{})
	fmt.Fprintln(w, "entries:", entries(m))
	// end::map[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
