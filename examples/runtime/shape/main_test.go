package main

import (
	"reflect"
	"testing"
)

func TestFields(t *testing.T) {
	x := reflect.TypeFor[Record]()
	f, ok := x.FieldByName("Name")
	if !ok || !reflect.DeepEqual(f.Index, []int{0, 0}) || !f.IsExported() {
		t.Fatal(f)
	}
	if len(reflect.VisibleFields(x)) != 4 {
		t.Fatal("visible")
	}
	if _, err := readName(Record{}); err == nil {
		t.Fatal("nil traversal")
	}
}
func TestTags(t *testing.T) {
	x := reflect.TypeFor[Header]()
	f, _ := x.FieldByName("Hidden")
	s, ok := f.Tag.Lookup("wire")
	if !ok || s != "" {
		t.Fatal("empty tag")
	}
	if _, ok := f.Tag.Lookup("absent"); ok {
		t.Fatal("absent tag")
	}
}
func TestMethods(t *testing.T) {
	x := reflect.TypeFor[Record]()
	if x.NumMethod() != 1 || reflect.PointerTo(x).NumMethod() != 2 {
		t.Fatal("method sets")
	}
	m, ok := x.MethodByName("Read")
	if !ok || m.Type.NumIn() != 1 || !m.IsExported() {
		t.Fatal("method metadata")
	}
	if reflect.ValueOf(Record{}).MethodByName("Read").Type().NumIn() != 0 {
		t.Fatal("bound method")
	}
}
