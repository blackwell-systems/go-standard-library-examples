package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
)

// tag::sequence[]
func firstTwo(x any) ([]int64, error) {
	v := reflect.ValueOf(x)
	switch v.Kind() {
	case reflect.Slice:
	case reflect.Func:
		if v.IsNil() || !v.Type().CanSeq2() {
			return nil, errors.New("need a two-value sequence")
		}
	default:
		return nil, errors.New("need a slice or a sequence")
	}
	var out []int64
	for _, e := range v.Seq2() {
		if !e.CanInt() {
			return nil, errors.New("need integers")
		}
		out = append(out, e.Int())
		if len(out) == 2 {
			break
		}
	}
	return out, nil
}

// end::sequence[]

func run(w io.Writer) error {
	// tag::use[]
	calls := 0
	squares := func(yield func(int, int) bool) {
		for i := range 5 {
			calls++
			if !yield(i, i*i) {
				return
			}
		}
	}
	for _, x := range []any{[]int16{3, 5, 7}, squares, "oak"} {
		out, err := firstTwo(x)
		fmt.Fprintln(w, out, err)
	}
	fmt.Fprintln(w, "values produced:", calls)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
