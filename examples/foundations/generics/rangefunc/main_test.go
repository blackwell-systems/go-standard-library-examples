package main

import "testing"

func TestEarlyReturn(t *testing.T) {
	finished := 0
	first := func() int {
		for n := range Count(4, func() { finished++ }) {
			return n
		}
		return -1
	}
	if first() != 0 || finished != 1 {
		t.Fatal("early return did not finish producer")
	}
}

func TestInvalidYield(t *testing.T) {
	bad := func(yield func(int) bool) {
		yield(1)
		yield(2)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("expected invalid-yield panic")
		}
	}()
	for range bad {
		break
	}
}
