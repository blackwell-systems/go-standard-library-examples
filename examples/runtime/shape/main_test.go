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
	f, _ := x.FieldByName("Note")
	s, ok := f.Tag.Lookup("wire")
	if !ok || s != "" {
		t.Fatal("empty tag")
	}
	if _, ok := f.Tag.Lookup("absent"); ok {
		t.Fatal("absent tag")
	}
}
