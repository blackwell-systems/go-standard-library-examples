package main

import (
	"slices"
	"testing"
)

func TestSequenceLifetimes(t *testing.T) {
	data := []int{1, 2, 3}
	all := All(data)
	if !slices.Equal(slices.Collect(all), data) ||
		!slices.Equal(slices.Collect(all), data) {
		t.Fatal("sequence did not restart")
	}
	remaining := Remaining(data)
	for range remaining {
		break
	}
	if !slices.Equal(slices.Collect(remaining), []int{2, 3}) ||
		len(slices.Collect(remaining)) != 0 {
		t.Fatal("single-use cursor did not advance")
	}
}
