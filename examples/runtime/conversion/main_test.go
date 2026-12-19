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
func TestEquality(t *testing.T) {
	v := reflect.ValueOf(struct{ X any }{[]int{1}})
	if !v.Type().Comparable() || v.Comparable() {
		t.Fatal("comparability")
	}
	a := reflect.ValueOf(3)
	if !a.Equal(reflect.ValueOf(3)) || a.Equal(reflect.ValueOf(int64(3))) {
		t.Fatal("equal")
	}
	type node struct{ Next *node }
	x, y := new(node), new(node)
	x.Next = x
	y.Next = y
	if !reflect.DeepEqual(x, y) || reflect.DeepEqual([]int(nil), []int{}) {
		t.Fatal("deep equality")
	}
}
