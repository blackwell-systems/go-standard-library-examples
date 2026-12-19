package main

import (
	"bytes"
	"container/heap"
	"os"
	"testing"
)

func checkHeap(t *testing.T, q queue) {
	t.Helper()
	for i, p := range q {
		if p.index != i {
			t.Fatal("index", i, p.index)
		}
		if i > 0 && q.Less(i, (i-1)/2) {
			t.Fatal("heap order", i)
		}
	}
}

func TestQueue(t *testing.T) {
	q := queue{
		&item{name: "A", priority: 4, index: 0},
		&item{name: "B", priority: 2, index: 1},
		&item{name: "C", priority: 2, index: 2},
	}
	heap.Init(&q)
	checkHeap(t, q)
	a := q.add("D", 3)
	checkHeap(t, q)
	q.change(a, 1)
	checkHeap(t, q)
	if q[0] != a {
		t.Fatal("decrease priority")
	}
	q.change(a, 9)
	checkHeap(t, q)
	old := q[:len(q)]
	if heap.Remove(&q, a.index) != a || a.index != -1 ||
		old[len(old)-1] != nil {
		t.Fatal("remove and clear tail")
	}
	checkHeap(t, q)
	for _, name := range []string{"B", "C", "A"} {
		old := q[:len(q)]
		p, ok := q.take()
		if !ok || p.name != name || p.index != -1 ||
			old[len(old)-1] != nil {
			t.Fatal(name, p, ok)
		}
		checkHeap(t, q)
	}
	if _, ok := q.take(); ok {
		t.Fatal("empty queue")
	}
}

func TestForeignItems(t *testing.T) {
	var q, other queue
	q.add("A", 1)
	b := other.add("B", 2)
	if b.index != 0 || q.change(b, 0) || q.cancel(b) ||
		b.priority != 2 || q.Len() != 1 {
		t.Fatal("item of another queue accepted")
	}
	p, _ := q.take()
	if q.change(p, 3) || q.cancel(p) || p.priority != 1 {
		t.Fatal("removed item accepted")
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
