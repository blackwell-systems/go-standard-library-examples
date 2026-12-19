package main

import (
	"reflect"
	"testing"
)

func TestMap(t *testing.T) {
	m := map[string]int{"zero": 0}
	v := reflect.ValueOf(m)
	if !v.MapIndex(reflect.ValueOf("zero")).IsValid() || v.MapIndex(reflect.ValueOf("missing")).IsValid() {
		t.Fatal("presence")
	}
	v.SetMapIndex(reflect.ValueOf("zero"), reflect.Value{})
	if len(m) != 0 {
		t.Fatal(m)
	}
	it := v.MapRange()
	it.Reset(reflect.ValueOf(map[string]int{"a": 1}))
	if !it.Next() || it.Key().String() != "a" {
		t.Fatal("reset")
	}
	it.Reset(reflect.Value{})
	it.Reset(v)
	if it.Next() {
		t.Fatal("empty map")
	}
}

func TestSliceOperations(t *testing.T) {
	s := []int{1, 2}
	v := reflect.ValueOf(&s).Elem()
	v.Grow(2)
	v.SetLen(4)
	v.Index(2).SetInt(3)
	v.Index(3).SetInt(4)
	if v.Len() != 4 || v.Cap() < 4 {
		t.Fatal(s)
	}
	v.SetCap(4)
	if v.Cap() != 4 {
		t.Fatal(v.Cap())
	}
	reflect.Swapper(s)(0, 3)
	if s[0] != 4 || s[3] != 1 {
		t.Fatal(s)
	}
	d := make([]int, 2)
	if reflect.Copy(reflect.ValueOf(d), v) != 2 || !reflect.DeepEqual(d, []int{4, 2}) {
		t.Fatal(d)
	}
	v.Clear()
	if !reflect.DeepEqual(s, []int{0, 0, 0, 0}) {
		t.Fatal(s)
	}
	a := reflect.AppendSlice(v, reflect.ValueOf([]int{5, 6}))
	if a.Len() != 6 || a.Index(4).Int() != 5 {
		t.Fatal(a)
	}
}
