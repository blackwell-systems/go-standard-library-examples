//go:build go1.26

package main

import (
	"reflect"
	"testing"
)

func TestIterators(t *testing.T) {
	v := reflect.ValueOf(Record{})
	n := 0
	for f := range v.Type().Fields() {
		if f.Name != "Header" {
			t.Fatal(f)
		}
		n++
		break
	}
	if n != 1 {
		t.Fatal(n)
	}
	n = 0
	for f, x := range v.Fields() {
		if f.Type != x.Type() {
			t.Fatal(f)
		}
		n++
	}
	if n != 2 {
		t.Fatal(n)
	}
	ft := reflect.TypeFor[func(int, string) bool]()
	n = 0
	for x := range ft.Ins() {
		if x != ft.In(n) {
			t.Fatal(x)
		}
		n++
	}
	if n != 2 {
		t.Fatal(n)
	}
	n = 0
	for x := range ft.Outs() {
		if x != ft.Out(n) {
			t.Fatal(x)
		}
		n++
	}
	if n != 1 {
		t.Fatal(n)
	}
}
