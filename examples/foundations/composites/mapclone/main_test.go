package main

import "testing"

func TestClone(t *testing.T) {
	if clone(nil) != nil || clone(map[string][]int{}) == nil {
		t.Fatal("nil and empty must remain distinct")
	}
	src := map[string][]int{"a": {1}, "b": nil}
	dst := clone(src)
	dst["a"][0] = 2
	delete(dst, "b")
	if src["a"][0] != 2 || len(src) != 2 || len(dst) != 1 {
		t.Fatal("expected shallow copy with independent entries")
	}
}
