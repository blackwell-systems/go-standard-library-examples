package main

import (
	"reflect"
	"testing"
)

func TestCall(t *testing.T) {
	fn := func(x int) int { return x + 1 }
	v, e := call(fn, 2)
	if e != nil || v[0].Int() != 3 {
		t.Fatal(v, e)
	}
	for _, a := range []any{nil, "2", int8(2)} {
		if _, e := call(fn, a); e == nil {
			t.Fatal(a)
		}
	}
	if _, e := call((func(int) int)(nil), 2); e == nil {
		t.Fatal("nil func")
	}
	if _, e := call(func(...int) {}, 2); e == nil {
		t.Fatal("variadic")
	}
}

func TestVariadic(t *testing.T) {
	v := reflect.ValueOf(func(xs ...int) int { return len(xs) })
	a := v.Call([]reflect.Value{reflect.ValueOf(1), reflect.ValueOf(2)})
	b := v.CallSlice([]reflect.Value{reflect.ValueOf([]int{1, 2})})
	if a[0].Int() != 2 || b[0].Int() != 2 {
		t.Fatal(a, b)
	}
}

func TestHalving(t *testing.T) {
	half := halving()
	if n, err := half(8); n != 4 || err != nil {
		t.Fatal(n, err)
	}
	if _, err := half(7); err == nil {
		t.Fatal("accepted odd number")
	}
}
