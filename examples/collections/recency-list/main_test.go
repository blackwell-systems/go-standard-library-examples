package main

import (
	"bytes"
	"container/list"
	"os"
	"slices"
	"testing"
)

func TestRecency(t *testing.T) {
	r := newRecency()
	if _, ok := r.evict(); ok {
		t.Fatal("empty eviction")
	}
	r.touch("A")
	original := r.nodes["A"]
	r.touch("B")
	r.touch("A")
	if r.nodes["A"] != original ||
		!slices.Equal(r.keys(), []string{"A", "B"}) {
		t.Fatal("touch must move the existing node")
	}
	key, ok := r.evict()
	if !ok || key != "B" || r.nodes["B"] != nil ||
		r.order.Len() != len(r.nodes) {
		t.Fatal("eviction must update both structures")
	}
}

func TestForeignElement(t *testing.T) {
	var a, b list.List
	a.PushBack("local")
	foreign := b.PushBack("foreign")
	a.MoveToFront(foreign)
	if a.InsertBefore("other", foreign) != nil ||
		a.InsertAfter("other", foreign) != nil ||
		a.Len() != 1 || b.Len() != 1 {
		t.Fatal("foreign membership")
	}
}

func TestRemoveDuringTraversal(t *testing.T) {
	var l list.List
	for _, value := range []int{1, 2, 3, 4} {
		l.PushBack(value)
	}
	for e := l.Front(); e != nil; {
		next := e.Next()
		if e.Value.(int)%2 == 0 {
			l.Remove(e)
		}
		e = next
	}
	if l.Len() != 2 || l.Front().Value != 1 || l.Back().Value != 3 {
		t.Fatal("saved successor traversal")
	}
}

// C48-2: isolated misuse; not a supported membership contract.
func TestStaleHandleAfterInitObservation(t *testing.T) {
	var l list.List
	stale := l.PushBack("old")
	l.Init()
	if l.Len() != 0 {
		t.Fatal("Init did not clear length")
	}
	l.Remove(stale)
	if l.Len() != -1 {
		t.Fatal("pinned stale-handle observation changed")
	}
}

func TestRelativeInsertionAndBackwardTraversal(t *testing.T) {
	l := list.New()
	b := l.PushFront("B")
	a := l.InsertBefore("A", b)
	c := l.InsertAfter("C", b)
	if l.Len() != 3 || l.Front() != a || l.Back() != c ||
		a.Next() != b || b.Prev() != a || b.Next() != c || c.Prev() != b ||
		a.Prev() != nil || c.Next() != nil {
		t.Fatal("relative insertion")
	}
	l.MoveToBack(a)
	var got []string
	for e := l.Back(); e != nil; e = e.Prev() {
		got = append(got, e.Value.(string))
	}
	if !slices.Equal(got, []string{"A", "C", "B"}) || l.Back() != a {
		t.Fatal(got)
	}
	if l.Remove(a) != "A" || a.Next() != nil || a.Prev() != nil || l.Len() != 2 {
		t.Fatal("removed handle")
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
