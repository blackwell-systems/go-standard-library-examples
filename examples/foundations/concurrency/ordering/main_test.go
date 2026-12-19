package main

import "testing"

func TestAcknowledged(t *testing.T) {
	for range 100 {
		if got := acknowledged(); got != 7 {
			t.Fatal(got)
		}
	}
}

func TestQueued(t *testing.T) {
	if accepted, first := queued(); accepted || first != 1 {
		t.Fatal(accepted, first)
	}
}
