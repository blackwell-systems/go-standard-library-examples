package main

import (
	"reflect"
	"testing"
	"unsafe"
)

func TestAdmit(t *testing.T) {
	x := reflect.TypeFor[report]()
	v, e := admit(x, []field{{"Count", "-128"}, {"Name", "oak"}})
	if e != nil || v.Interface().(report) != (report{"oak", -128}) {
		t.Fatal(v, e)
	}
	for _, f := range [][]field{{}, {{"Name", "oak"}}, {{"Name", "oak"}, {"Count", "128"}}, {{"Name", ""}, {"Count", "1"}}, {{"Name", "oak"}, {"Name", "elm"}}, {{"Name", "oak"}, {"Unknown", "7"}}} {
		v, e := admit(x, f)
		if e == nil || v.IsValid() {
			t.Fatal(f, v, e)
		}
	}
	if v, e := admit(nil, nil); e == nil || v.IsValid() {
		t.Fatal("nil schema")
	}
}
func TestSelectedSchema(t *testing.T) {
	v, e := admit(reflect.TypeFor[summary](), []field{{"Name", "elm"}, {"Count", "128"}})
	if e != nil || v.Interface().(summary) != (summary{128, "elm"}) {
		t.Fatal(v, e)
	}
	if v, e := admit(reflect.TypeFor[struct {
		Name  string
		Count int8
	}](), nil); e == nil || v.IsValid() {
		t.Fatal("unapproved shape")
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
func TestSelect(t *testing.T) {
	c := make(chan int, 1)
	v := reflect.ValueOf(c)
	cases := []reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: v}, {Dir: reflect.SelectDefault}}
	i, _, ok := reflect.Select(cases)
	if i != 1 || ok {
		t.Fatal(i, ok)
	}
	c <- 4
	i, x, ok := reflect.Select(cases)
	if i != 0 || !ok || x.Int() != 4 {
		t.Fatal(i, x, ok)
	}
}
