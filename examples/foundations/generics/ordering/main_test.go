package main

import (
	"cmp"
	"math"
	"testing"
)

func TestOrdering(t *testing.T) {
	var m Millis = Earlier(Millis(30), Millis(12))
	if m != 12 {
		t.Fatal(m)
	}
	n := math.NaN()
	if !cmp.Less(n, 1) || cmp.Compare(n, n) != 0 ||
		cmp.Compare(math.Copysign(0, -1), 0) != 0 {
		t.Fatal("unexpected floating-point order")
	}
	if compareJob(Job{2, "a"}, Job{2, "b"}) >= 0 ||
		compareJob(Job{2, "a"}, Job{1, "a"}) >= 0 {
		t.Fatal("priority or tie-break order")
	}
}

func TestOr(t *testing.T) {
	calls := 0
	next := func() int { calls++; return 9 }
	if cmp.Or(3, next()) != 3 || calls != 1 {
		t.Fatal("argument was not evaluated")
	}
	var v any = []int{1}
	if got := cmp.Or[any](nil, v).([]int); len(got) != 1 {
		t.Fatal(got)
	}
	if cmp.Or[int]() != 0 {
		t.Fatal("empty Or")
	}
}
