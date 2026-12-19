package main

import "testing"

func TestSavedReceiver(t *testing.T) {
	c := Counter(2)
	read, add := c.Value, c.Add
	c = 5
	add(3)
	if read() != 2 || c != 8 {
		t.Fatal("saved receivers have different copy semantics")
	}
	(*Counter).Add(&c, 2)
	if Counter.Value(c) != 10 {
		t.Fatal("explicit receiver was not used")
	}
}
