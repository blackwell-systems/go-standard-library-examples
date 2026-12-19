package main

import (
	"reflect"
	"testing"
)

func TestMethods(t *testing.T) {
	x := reflect.TypeFor[Counter]()
	if x.NumMethod() != 1 || reflect.PointerTo(x).NumMethod() != 2 {
		t.Fatal("method sets")
	}
	m, ok := x.MethodByName("Read")
	if !ok || m.Type.NumIn() != 1 || !m.IsExported() {
		t.Fatal("method metadata")
	}
	if reflect.ValueOf(Counter{}).MethodByName("Read").Type().NumIn() != 0 {
		t.Fatal("bound method")
	}
}

func TestMethodIterators(t *testing.T) {
	v := reflect.ValueOf(Counter{})
	n := 0
	for m, x := range v.Methods() {
		if m.Name != "Read" || x.Type().NumIn() != 0 {
			t.Fatal(m)
		}
		n++
	}
	if n != 1 {
		t.Fatal(n)
	}
	n = 0
	for m := range v.Type().Methods() {
		if m.Name != "Read" {
			t.Fatal(m)
		}
		n++
	}
	if n != 1 {
		t.Fatal(n)
	}
}

func TestNilInterface(t *testing.T) {
	var r interface{ Read() int }
	v := reflect.ValueOf(&r).Elem()
	if v.NumMethod() != 1 || !v.IsNil() {
		t.Fatal(v.NumMethod(), v.IsNil())
	}
	for _, f := range []func(){
		func() { v.Method(0) },
		func() { v.MethodByName("Read") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			f()
		}()
	}
	if v.MethodByName("Write").IsValid() {
		t.Error("found a missing method")
	}
}
