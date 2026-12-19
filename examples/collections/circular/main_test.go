package main

import (
	"bytes"
	"container/ring"
	"os"
	"slices"
	"testing"
)

func TestRingBoundaries(t *testing.T) {
	var empty *ring.Ring
	var zero ring.Ring
	if empty.Len() != 0 || zero.Len() != 1 ||
		zero.Next() != &zero || zero.Prev() != &zero {
		t.Fatal("nil and zero differ")
	}
	r := newRing(1, 2, 3, 4)
	if r.Move(1).Value != 2 || r.Move(-1).Value != 4 ||
		r.Move(4) != r {
		t.Fatal("circular movement")
	}
}

func TestDetachAndLink(t *testing.T) {
	r := newRing(1, 2, 3, 4)
	part := detach(r, 2)
	if !slices.Equal(values(r), []int{1, 4}) ||
		!slices.Equal(values(part), []int{2, 3}) {
		t.Fatal("detached subring")
	}
	old := r.Next()
	if r.Link(part) != old ||
		!slices.Equal(values(r), []int{1, 2, 3, 4}) {
		t.Fatal("link and returned successor")
	}
	if detach(r, 0) != nil || detach(r, -1) != nil ||
		detach(r, 4) != nil || r.Len() != 4 {
		t.Fatal("no-removal policy")
	}
	part = detach(r, 5)
	if part.Len() != 1 || r.Len() != 3 {
		t.Fatal("positive remainder")
	}
}

// C48-3: observe the pinned full-cycle result without using it as detached storage.
func TestFullCycleUnlinkObservation(t *testing.T) {
	r := newRing(1, 2, 3, 4)
	old := r.Next()
	got := r.Unlink(4)
	if got != old || got.Len() != 4 || r.Len() != 4 ||
		!slices.Equal(values(r), []int{1, 2, 3, 4}) {
		t.Fatal("pinned full-cycle alias observation changed")
	}
	if r.Unlink(0) != nil || r.Unlink(-1) != nil {
		t.Fatal("nonpositive unlink")
	}
}

func TestSameRingLink(t *testing.T) {
	r := newRing(1, 2, 3, 4)
	old := r.Next()
	third := old.Next()
	fourth := third.Next()
	removed := r.Link(fourth)
	if removed != old || !slices.Equal(values(r), []int{1, 4}) ||
		!slices.Equal(values(removed), []int{2, 3}) ||
		r.Prev() != fourth || removed.Prev() != third {
		t.Fatal("same-ring Link separates the intervening nodes")
	}
	if r.Link(removed) != fourth ||
		!slices.Equal(values(r), []int{1, 2, 3, 4}) {
		t.Fatal("link distinct rings")
	}
}

func TestOutput(t *testing.T) {
	want, err := os.ReadFile("stdout.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b.Bytes(), want) {
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}
