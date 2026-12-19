package main

import "testing"

func TestSlot(t *testing.T) {
	var s Slot[int]
	if v, ok := s.Get(); v != 0 || ok {
		t.Fatalf("empty: %v %v", v, ok)
	}
	s.Put(0)
	if v, ok := s.Get(); v != 0 || !ok {
		t.Fatalf("stored zero: %v %v", v, ok)
	}
	if got := ReadOr(s, -1); got != 0 {
		t.Fatalf("ReadOr = %v", got)
	}
}
