package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func TestStates(t *testing.T) {
	a, b, c := states()
	if !a || !b || !c {
		t.Fatal("states")
	}
	if reflect.ValueOf((*entry)(nil)).Elem().IsValid() {
		t.Fatal("nil Elem")
	}
}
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
func TestTypes(t *testing.T) {
	a, b := reflect.TypeFor[label](), reflect.TypeFor[string]()
	if a == b || a.Kind() != b.Kind() || a.Name() != "label" || a.PkgPath() == "" {
		t.Fatal("identity")
	}
	if reflect.TypeOf(nil) != nil || reflect.TypeOf((*entry)(nil)) != reflect.TypeFor[*entry]() {
		t.Fatal("dynamic type")
	}
}
func TestGolden(t *testing.T) {
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	w, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), w) {
		t.Fatalf("got %q want %q", b.Bytes(), w)
	}
}
