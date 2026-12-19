package main

import (
	"slices"
	"testing"
)

func TestMerge(t *testing.T) {
	for range 100 {
		got := merge(input(1, 3), input(2, 4))
		slices.Sort(got)
		if !slices.Equal(got, []int{1, 2, 3, 4}) {
			t.Fatal(got)
		}
	}
}

func TestNilAndEmpty(t *testing.T) {
	if got := merge(nil, input(7)); !slices.Equal(got, []int{7}) {
		t.Fatal(got)
	}
	if got := merge(input(), nil); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestSelectEvaluation(t *testing.T) {
	var calls int
	value := func() int {
		calls++
		return 1
	}
	var nilCh chan int
	select {
	case nilCh <- value():
		t.Fatal("nil send selected")
	default:
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
