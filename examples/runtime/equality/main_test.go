package main

import (
	"reflect"
	"testing"
)

func TestEquality(t *testing.T) {
	v := reflect.ValueOf(struct{ X any }{[]int{1}})
	if !v.Type().Comparable() || v.Comparable() {
		t.Fatal("comparability")
	}
	a := reflect.ValueOf(3)
	if !a.Equal(reflect.ValueOf(3)) || a.Equal(reflect.ValueOf(int64(3))) {
		t.Fatal("equal")
	}
	type node struct{ Next *node }
	x, y := new(node), new(node)
	x.Next = x
	y.Next = y
	if !reflect.DeepEqual(x, y) || reflect.DeepEqual([]int(nil), []int{}) {
		t.Fatal("deep equality")
	}
}
