package main

import (
	"iter"
	"slices"
	"testing"
)

func TestEarlyStop(t *testing.T) {
	done := 0
	next, stop := iter.Pull(Tracked([]int{0, 1}, func() {
		done++
	}))
	defer stop()
	if v, ok := next(); v != 0 || !ok || done != 0 {
		t.Fatal("first item or premature cleanup")
	}
	stop()
	stop()
	if v, ok := next(); v != 0 || ok || done != 1 {
		t.Fatal("stop did not terminate")
	}
}

func TestEqual(t *testing.T) {
	done := 0
	a := Tracked([]int{1, 2}, func() { done++ })
	b := Tracked([]int{9, 2}, func() { done++ })
	if Equal(a, b) || done != 2 {
		t.Fatal("both producers must stop on mismatch")
	}
	if Equal(slices.Values([]int{1}), slices.Values([]int{1, 2})) {
		t.Fatal("unequal lengths")
	}
}

func TestPanic(t *testing.T) {
	seq := iter.Seq[int](func(func(int) bool) { panic("probe") })
	next, stop := iter.Pull(seq)
	defer stop()
	defer func() {
		if recover() != "probe" {
			t.Fatal("panic was not propagated")
		}
	}()
	next()
}
