//go:build go1.25

package main

import (
	"reflect"
	"testing"
)

func TestTypeAssert(t *testing.T) {
	v := reflect.ValueOf("oak")
	if s, ok := reflect.TypeAssert[string](v); !ok || s != "oak" {
		t.Fatal(s, ok)
	}
	if _, ok := reflect.TypeAssert[int](v); ok {
		t.Fatal("wrong type")
	}
	if x, ok := reflect.TypeAssert[any](v); !ok || x != "oak" {
		t.Fatal(x, ok)
	}
	var p *int
	if x, ok := reflect.TypeAssert[*int](reflect.ValueOf(p)); !ok || x != nil {
		t.Fatal(x, ok)
	}
}
