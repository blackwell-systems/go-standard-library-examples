package main

import "testing"

func TestPromotedLiteral(t *testing.T) {
	got := Record{Row: 2}
	if got.Location.Row != 2 || got.Column != 0 || got.ID != 0 {
		t.Fatal(got)
	}
}
