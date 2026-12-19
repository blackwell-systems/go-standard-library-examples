package main

import (
	"slices"
	"strconv"
	"testing"
)

func TestMap(t *testing.T) {
	var nilBatch Batch[int]
	if nilBatch.Map(strconv.Itoa) != nil {
		t.Fatal("nil batch lost")
	}
	if (Batch[int]{}).Map(strconv.Itoa) == nil {
		t.Fatal("non-nil empty batch lost")
	}
	in := Batch[int]{12, 34}
	calls := 0
	got := in.Map(func(n int) string {
		calls++
		return strconv.Itoa(n)
	})
	if calls != len(in) || !slices.Equal(got, []string{"12", "34"}) {
		t.Fatalf("got %v, calls %d", got, calls)
	}
	got[0] = "changed"
	if !slices.Equal(in, []int{12, 34}) {
		t.Fatal("input changed")
	}
}
