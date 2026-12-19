package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestOwnership(t *testing.T) {
	shared, independent, length, capacity := ownership()
	if shared != 30 || independent != 40 ||
		length != 2 || capacity != 2 {
		t.Fatal(shared, independent, length, capacity)
	}
	nested := [][]int{{1, 2}}
	cloned := slices.Clone(nested)
	cloned[0][0] = 7
	if nested[0][0] != 7 {
		t.Fatal("Clone is shallow")
	}
	cloned[0] = []int{8}
	if !slices.Equal(nested[0], []int{7, 2}) {
		t.Fatal("outer backing storage should be independent")
	}
}

// C48-1: version-specific discrepancy with the Grow documentation.
func TestGrowNilObservation(t *testing.T) {
	if reserve(nil, 0) != nil {
		t.Fatal("zero growth from nil")
	}
	grown := reserve(nil, 4)
	if grown == nil || len(grown) != 0 || cap(grown) < 4 {
		t.Fatal("positive growth from nil")
	}
	grown = append(grown, 1, 2, 3, 4)
	if !slices.Equal(grown, []int{1, 2, 3, 4}) {
		t.Fatal(grown)
	}
	s := make([]int, 1, 5)
	s[0] = 9
	grown = reserve(s, 4)
	if &grown[0] != &s[0] || grown[0] != 9 {
		t.Fatal("existing append budget should suffice")
	}
}

func TestEmptyStorage(t *testing.T) {
	var nilSlice []int
	empty := []int{}
	if slices.Clone(nilSlice) != nil ||
		slices.Clip(nilSlice) != nil ||
		slices.Clone(empty) == nil ||
		slices.Concat[[]int]() != nil ||
		slices.Repeat(empty, 3) == nil {
		t.Fatal("nil and empty storage contracts")
	}
	if !slices.Equal(slices.Concat([]int{1}, []int{2}), []int{1, 2}) ||
		!slices.Equal(slices.Repeat([]int{1, 2}, 2), []int{1, 2, 1, 2}) {
		t.Fatal("sequence construction")
	}
}

func TestNegativeGrow(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("negative growth must panic")
		}
	}()
	reserve(nil, -1)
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
