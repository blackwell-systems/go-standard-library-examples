package main

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

func TestStates(t *testing.T) {
	if reflect.ValueOf(nil).IsValid() {
		t.Fatal("nil interface")
	}
	p := reflect.ValueOf((*entry)(nil))
	if !p.IsValid() || !p.IsNil() || p.Elem().IsValid() {
		t.Fatal("nil pointer")
	}
	if !reflect.Zero(reflect.TypeFor[entry]()).IsZero() {
		t.Fatal("zero struct")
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
