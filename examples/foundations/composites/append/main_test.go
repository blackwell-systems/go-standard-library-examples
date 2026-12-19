package main

import "testing"

func TestAppendSharing(t *testing.T) {
	a := [4]int{10, 20, 30, 40}
	s := a[:2]
	x := append(s, 99)
	if a[2] != 99 || len(x) != 3 || len(s) != 2 {
		t.Fatal("append within capacity must reuse storage")
	}
	y := append(s[:2:2], 77)
	y[0] = 11
	if a[0] != 10 || a[2] != 99 || y[2] != 77 {
		t.Fatal("append beyond capacity must detach")
	}
}
