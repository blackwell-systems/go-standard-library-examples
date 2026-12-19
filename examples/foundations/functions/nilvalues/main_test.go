package main

import "testing"

func TestTypedNil(t *testing.T) {
	var p *Record
	var n Namer = p
	if n == nil || n.Name() != "absent" {
		t.Fatal("typed nil should retain its dynamic type")
	}
}

func TestInterfaceComparisonPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("comparison should panic")
		}
	}()
	var a, b any = []int{1}, []int{1}
	_ = a == b
}
