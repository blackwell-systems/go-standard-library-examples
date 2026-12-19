package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
	"sort"
)

// tag::entries[]
func entries(m map[string]int) []string {
	v := reflect.ValueOf(m)
	var out []string
	for it := v.MapRange(); it.Next(); {
		k, n := it.Key().String(), it.Value().Int()
		out = append(out, fmt.Sprintf("%s=%d", k, n))
	}
	sort.Strings(out)
	return out
}

// end::entries[]
// tag::sequence[]
func prefix(v reflect.Value) []int64 {
	if !v.IsValid() || !v.Type().CanSeq2() {
		return nil
	}
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Func {
		return nil
	}
	if v.Kind() == reflect.Func && v.IsNil() {
		return nil
	}
	var out []int64
	for _, x := range v.Seq2() {
		if !x.CanInt() {
			break
		}
		out = append(out, x.Int())
		if len(out) == 2 {
			break
		}
	}
	return out
}

// end::sequence[]
func run(w io.Writer) error {
	m := map[string]int{"oak": 3, "elm": 5}
	v := reflect.ValueOf(m)
	missing := !v.MapIndex(reflect.ValueOf("ash")).IsValid()
	v.SetMapIndex(reflect.ValueOf("oak"), reflect.Value{})
	s := reflect.MakeSlice(reflect.TypeFor[[]int](), 0, 2)
	s = reflect.Append(s, reflect.ValueOf(3), reflect.ValueOf(5), reflect.ValueOf(7))
	_, e := fmt.Fprintf(w, "missing=%t entries=%v\nprefix=%v\n", missing, entries(m), prefix(s))
	return e
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
