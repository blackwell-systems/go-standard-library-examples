package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::call[]
func call(fn any, args ...any) ([]reflect.Value, error) {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		return nil, errors.New("need a function")
	}
	t := v.Type()
	if t.IsVariadic() || len(args) != t.NumIn() {
		return nil, errors.New("wrong number of arguments")
	}
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		x := reflect.ValueOf(a)
		if !x.IsValid() || !x.Type().AssignableTo(t.In(i)) {
			return nil, fmt.Errorf("argument %d: have %T, need %v",
				i, a, t.In(i))
		}
		in[i] = x
	}
	return v.Call(in), nil
}

// end::call[]

// tag::make[]
func halving() func(int) (int, error) {
	t := reflect.TypeFor[func(int) (int, error)]()
	noError := reflect.Zero(reflect.TypeFor[error]())
	f := reflect.MakeFunc(t, func(in []reflect.Value) []reflect.Value {
		n := int(in[0].Int())
		if n%2 != 0 {
			err := errors.New("odd number")
			v := reflect.ValueOf(&err).Elem() // of type error
			return []reflect.Value{in[0], v}
		}
		return []reflect.Value{reflect.ValueOf(n / 2), noError}
	})
	return f.Interface().(func(int) (int, error))
}

// end::make[]

func run(w io.Writer) error {
	// tag::use-call[]
	add := func(a, b int) int { return a + b }
	out, err := call(add, 3, 5)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "sum:", out[0].Int())
	_, err = call(add, 3, "5")
	fmt.Fprintln(w, "rejected:", err)

	count := reflect.ValueOf(func(n ...int) int { return len(n) })
	one, two := reflect.ValueOf(1), reflect.ValueOf(2)
	list := reflect.ValueOf([]int{1, 2, 3})
	a := count.Call([]reflect.Value{one, two})
	b := count.CallSlice([]reflect.Value{list})
	fmt.Fprintln(w, "variadic:", a[0].Int(), b[0].Int())
	// end::use-call[]

	// tag::use-make[]
	half := halving()
	for _, n := range []int{8, 7} {
		result, err := half(n)
		fmt.Fprintf(w, "half(%d) = %d, %v\n", n, result, err)
	}
	// end::use-make[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
