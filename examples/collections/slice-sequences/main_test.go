package main

import (
	"bytes"
	"cmp"
	"iter"
	"os"
	"slices"
	"testing"
)

func TestSequences(t *testing.T) {
	x := []int{3, 1, 2, 4}
	var indices []int
	for i := range slices.Backward(x) {
		indices = append(indices, i)
	}
	if !slices.Equal(indices, []int{3, 2, 1, 0}) {
		t.Fatal("original indices")
	}
	calls := 0
	for i, v := range slices.All(x) {
		calls++
		if i != 0 || v != 3 {
			t.Fatal(i, v)
		}
		break
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	empty := iter.Seq[int](func(yield func(int) bool) {})
	if slices.Collect(empty) != nil ||
		slices.AppendSeq([]int(nil), empty) != nil ||
		slices.AppendSeq([]int{}, empty) == nil {
		t.Fatal("empty materialization")
	}
	if !slices.Equal(slices.Sorted(slices.Values(x)), []int{1, 2, 3, 4}) ||
		!slices.Equal(x, []int{3, 1, 2, 4}) {
		t.Fatal("sorted copy")
	}
	for chunk := range slices.Chunk(x, 3) {
		if cap(chunk) != len(chunk) {
			t.Fatal("clipped chunks")
		}
	}
	for chunk := range slices.Chunk(x, 3) {
		chunk[0] = 9
		break
	}
	if x[0] != 9 {
		t.Fatal("chunks borrow storage")
	}
}

func TestInvalidChunk(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nonpositive size must panic")
		}
	}()
	for range slices.Chunk([]int{1}, 0) {
	}
}

func TestComparatorMaterialization(t *testing.T) {
	type entry struct {
		key int
		id  string
	}
	input := []entry{{2, "B"}, {1, "C"}, {2, "A"}}
	byKey := func(a, b entry) int { return cmp.Compare(a.key, b.key) }
	byKeyID := func(a, b entry) int {
		if n := byKey(a, b); n != 0 {
			return n
		}
		return cmp.Compare(a.id, b.id)
	}
	stable := slices.SortedStableFunc(slices.Values(input), byKey)
	ordered := slices.SortedFunc(slices.Values(input), byKeyID)
	if !slices.Equal(stable, []entry{{1, "C"}, {2, "B"}, {2, "A"}}) ||
		!slices.Equal(ordered, []entry{{1, "C"}, {2, "A"}, {2, "B"}}) ||
		!slices.Equal(input, []entry{{2, "B"}, {1, "C"}, {2, "A"}}) {
		t.Fatal(stable, ordered, input)
	}
	stable[0].id = "changed"
	if input[1].id != "C" {
		t.Fatal("independent outer slice")
	}
	empty := iter.Seq[entry](func(yield func(entry) bool) {})
	// Both functions document: "If seq is empty, the result is nil."
	if slices.SortedFunc(empty, byKey) != nil ||
		slices.SortedStableFunc(empty, byKey) != nil {
		t.Fatal("empty sequence")
	}
}

func TestYieldStop(t *testing.T) {
	x := []int{1, 2, 3}
	calls := 0
	slices.Values(x)(func(int) bool {
		calls++
		return false
	})
	if calls != 1 {
		t.Fatal("producer must stop after false", calls)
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
