package main

import "testing"

func TestCalculate(t *testing.T) {
	if got := calculate(7); got != 49 {
		t.Fatalf("calculate = %d, want 49", got)
	}
}

func TestCompleted(t *testing.T) {
	if got := completed(); got != "finished" {
		t.Fatalf("completed = %q", got)
	}
}
