package main

import "testing"

func TestCapacity(t *testing.T) {
	slots := make(chan struct{}, 2)
	if !tryAcquire(slots) || !tryAcquire(slots) || tryAcquire(slots) {
		t.Fatal("admission limit violated")
	}
	release(slots)
	if !tryAcquire(slots) {
		t.Fatal("released slot unavailable")
	}
	release(slots)
	release(slots)
	if len(slots) != 0 {
		t.Fatal("slots not released")
	}
}
