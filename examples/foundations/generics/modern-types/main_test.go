package main

import "testing"

func TestMergePair(t *testing.T) {
	var got Permissions = MergePair(Permissions(1), Permissions(2))
	if got != 3 || MergePair(got, got) != got {
		t.Fatalf("unexpected permission set %d", got)
	}
}

func TestAlias(t *testing.T) {
	var a LegacyEntries[int] = Entries[int]{1, 2}
	var b Entries[int] = a
	if a.Count() != 2 || b.Count() != 2 {
		t.Fatal("alias did not retain method")
	}
}
