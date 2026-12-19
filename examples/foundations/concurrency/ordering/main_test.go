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
	if got := queued(); got != 1 {
		t.Fatal(got)
	}
}
