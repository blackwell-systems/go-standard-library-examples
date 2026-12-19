package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::call[]
func call(fn any, args ...any) ([]reflect.Value, error) {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		return nil, fmt.Errorf("need function")
	}
	t := v.Type()
	if t.IsVariadic() || len(args) != t.NumIn() {
		return nil, fmt.Errorf("need exact fixed arity")
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		x := reflect.ValueOf(a)
		if !x.IsValid() || !x.Type().AssignableTo(t.In(i)) {
			return nil, fmt.Errorf("argument %d", i)
		}
		in[i] = x
	}
	return v.Call(in), nil
}

// end::call[]
// tag::make[]
func doubling() func(int) int {
	t := reflect.TypeFor[func(int) int]()
	v := reflect.MakeFunc(t, func(in []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(int(in[0].Int()) * 2)}
	})
	return v.Interface().(func(int) int)
}

// end::make[]
func run(w io.Writer) error {
	out, e := call(func(a, b int) int { return a + b }, 3, 5)
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "call=%d generated=%d\n", out[0].Int(), doubling()(7))
	return e
}
func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
