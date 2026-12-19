package main

import (
	"iter"
	"slices"
	"testing"
)

func TestTake(t *testing.T) {
	starts, visits, finishes := 0, 0, 0
	source := iter.Seq[int](func(yield func(int) bool) {
		starts++
		defer func() { finishes++ }()
		for i := 1; i <= 6; i++ {
			visits++
			if !yield(i) {
				return
			}
		}
	})
	if len(slices.Collect(Take(source, 0))) != 0 || starts != 0 {
		t.Fatal("zero limit started the source")
	}
	even := Filter(source, func(n int) bool { return n%2 == 0 })
	text := Transform(even, func(n int) int { return n * 10 })
	if !slices.Equal(slices.Collect(Take(text, 2)), []int{20, 40}) ||
		visits != 4 || finishes != 1 {
		t.Fatalf("over-consumption: %d visits, %d finishes", visits, finishes)
	}
	for range text {
		break
	}
	if visits != 6 || finishes != 2 {
		t.Fatal("consumer break was not propagated")
	}
}

func TestParse(t *testing.T) {
	count := 0
	for _, err := range Parse(slices.Values([]string{"1", "x", "2"})) {
		count++
		if count == 2 && err == nil {
			t.Fatal("expected failure")
		}
	}
	if count != 2 {
		t.Fatal("parse continued after failure")
	}
}
