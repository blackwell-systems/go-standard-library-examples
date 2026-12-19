package main

import (
	"reflect"
	"testing"
)

func TestUpdate(t *testing.T) {
	x := entry{}
	if err := setName(&x, "oak"); err != nil || x.Name != "oak" {
		t.Fatalf("%v %#v", err, x)
	}
	for _, v := range []any{nil, (*entry)(nil), x, new(int), &struct{ Name int }{}, &struct{ Other string }{}, &struct{ *entry }{}} {
		if setName(v, "x") == nil {
			t.Fatalf("accepted %T", v)
		}
	}
}

func TestAccess(t *testing.T) {
	x := entry{}
	v := reflect.ValueOf(&x).Elem()
	f := v.FieldByName("hidden")
	if !f.CanAddr() || f.CanSet() || f.CanInterface() {
		t.Fatal("unexported access")
	}
	if reflect.ValueOf(x).CanAddr() || reflect.ValueOf(x).CanSet() {
		t.Fatal("value copy")
	}
	if !v.FieldByName("Name").CanInterface() {
		t.Fatal("exported access")
	}
}
