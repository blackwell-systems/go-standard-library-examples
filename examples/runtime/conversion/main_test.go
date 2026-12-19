package main

import (
	"reflect"
	"testing"
)

func TestNarrow(t *testing.T) {
	for _, n := range []int64{-128, 127} {
		v, e := narrow(n)
		if e != nil || int64(v) != n {
			t.Fatal(v, e)
		}
	}
	for _, n := range []int64{-129, 128} {
		if _, e := narrow(n); e == nil {
			t.Fatal(n)
		}
	}
}

func TestConvert(t *testing.T) {
	s := []int{1, 2}
	p, e := pair(s)
	if e != nil {
		t.Fatal(e)
	}
	s[0] = 9
	if p != [2]int{1, 2} {
		t.Fatal(p)
	}
	v := reflect.ValueOf([]int{1})
	a := reflect.TypeFor[[2]int]()
	if !v.Type().ConvertibleTo(a) || v.CanConvert(a) {
		t.Fatal("type/value distinction")
	}
}
