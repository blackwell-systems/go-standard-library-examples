package main

import (
	"fmt"
	"io"
	"os"
	"reflect"
)

func run(w io.Writer) error {
	// tag::comparable[]
	type box struct{ X any }
	number, slice := box{3}, box{[]int{3}}
	for _, b := range []box{number, slice} {
		v := reflect.ValueOf(b)
		fmt.Fprintf(w, "%v: type comparable=%t value comparable=%t\n",
			b, v.Type().Comparable(), v.Comparable())
	}
	a, b := reflect.ValueOf(number), reflect.ValueOf(box{3})
	fmt.Fprintln(w, "Equal:", a.Equal(b))
	// end::comparable[]

	// tag::deep[]
	equal := func(name string, x, y any) {
		fmt.Fprintf(w, "%s: %t\n", name, reflect.DeepEqual(x, y))
	}
	equal("slices in boxes", slice, box{[]int{3}})
	equal("nil and empty slice", []int(nil), []int{})
	equal("int and int64", 3, int64(3))

	p, q := &box{3}, &box{3}
	equal("pointers", p, q)
	equal("map values", map[string]*box{"k": p}, map[string]*box{"k": q})
	equal("map keys", map[*box]string{p: "v"}, map[*box]string{q: "v"})
	// end::deep[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
