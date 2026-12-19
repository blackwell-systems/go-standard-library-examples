package main

import (
	"reflect"
	"testing"
)

func TestConstruct(t *testing.T) {
	x := reflect.TypeFor[int]()
	a := reflect.ArrayOf(2, x)
	s := reflect.SliceOf(x)
	m := reflect.MapOf(reflect.TypeFor[string](), x)
	c := reflect.ChanOf(reflect.BothDir, x)
	f := reflect.FuncOf([]reflect.Type{x}, []reflect.Type{x}, false)
	st := reflect.StructOf([]reflect.StructField{{Name: "Count", Type: x}})
	v := reflect.New(st).Elem()
	v.Field(0).SetInt(7)
	if a.Len() != 2 || s.Elem() != x || m.Elem() != x || c.ChanDir() != reflect.BothDir || f != reflect.TypeFor[func(int) int]() || v.Field(0).Int() != 7 {
		t.Fatal("construction")
	}
}
