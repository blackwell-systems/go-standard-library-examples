package main

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestLowLevel(t *testing.T) {
	x := 7
	v := reflect.NewAt(reflect.TypeFor[int](), unsafe.Pointer(&x)).Elem()
	v.SetInt(9)
	if x != 9 {
		t.Fatal(x)
	}
	a := [3]int{1, 2, 3}
	s := reflect.SliceAt(reflect.TypeFor[int](), unsafe.Pointer(&a[0]), len(a))
	s.Index(1).SetInt(8)
	if a[1] != 8 || s.Len() != 3 || s.Cap() != 3 {
		t.Fatal(a, s)
	}
	if s.UnsafePointer() != unsafe.Pointer(&a[0]) {
		t.Fatal("view pointer")
	}
}
