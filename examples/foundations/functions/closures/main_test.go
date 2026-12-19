package main

import "testing"

func TestCounter(t *testing.T) {
	a, b := counter(0), counter(10)
	alias := a
	got := []int{a(), b(), alias(), a()}
	want := []int{1, 11, 2, 3}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
