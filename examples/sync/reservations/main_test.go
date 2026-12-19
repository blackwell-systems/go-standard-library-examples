package main

import "testing"

func TestReservation(t *testing.T) {
	for range 100 {
		a, b, c := run(true)
		if a != 2 || b != -3 || c != 8 {
			t.Fatalf("split: %d %d %d", a, b, c)
		}
		a, b, c = run(false)
		if a != 1 || b != 1 || c != 4 {
			t.Fatalf("locked: %d %d %d", a, b, c)
		}
	}
}

func TestReserveBounds(t *testing.T) {
	s := stock{available: 5}
	for _, n := range []int{-1, 0, 6} {
		if s.reserve(n) || s.available != 5 || s.reserved != 0 {
			t.Fatalf("invalid request %d changed stock", n)
		}
	}
	if !s.reserve(5) || s.available != 0 || s.reserved != 5 {
		t.Fatal("exact capacity failed")
	}
}
