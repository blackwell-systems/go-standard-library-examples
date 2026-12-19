package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::narrow[]
func narrow(n int64) (int8, error) {
	v := reflect.New(reflect.TypeFor[int8]()).Elem()
	if v.OverflowInt(n) {
		return 0, fmt.Errorf("out of range")
	}
	v.SetInt(n)
	return int8(v.Int()), nil
}

// end::narrow[]
// tag::convert[]
func pair(s []int) ([2]int, error) {
	v := reflect.ValueOf(s)
	t := reflect.TypeFor[[2]int]()
	if !v.CanConvert(t) {
		return [2]int{}, fmt.Errorf("short slice")
	}
	return v.Convert(t).Interface().([2]int), nil
}

// end::convert[]
func run(w io.Writer) error {
	n, e := narrow(127)
	if e != nil {
		return e
	}
	_, over := narrow(128)
	p, e := pair([]int{3, 5})
	if e != nil {
		return e
	}
	_, short := pair([]int{3})
	v := reflect.ValueOf(struct{ X any }{[]int{1}})
	_, e = fmt.Fprintf(w, "narrow=%d overflow=%t\npair=%v short=%t\ntype-comparable=%t value-comparable=%t\nnil-empty-equal=%t\n", n, over != nil, p, short != nil, v.Type().Comparable(), v.Comparable(), reflect.DeepEqual([]int(nil), []int{}))
	return e
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
