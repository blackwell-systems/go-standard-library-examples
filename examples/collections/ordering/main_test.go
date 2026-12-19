package main

import (
	"bytes"
	"cmp"
	"math"
	"os"
	"slices"
	"testing"
)

func TestOrdering(t *testing.T) {
	input := []record{{2, "B"}, {1, "C"}, {2, "A"}}
	stable := slices.Clone(input)
	slices.SortStableFunc(stable, byKey)
	if !slices.Equal(stable, []record{{1, "C"}, {2, "B"}, {2, "A"}}) {
		t.Fatal(stable)
	}
	slices.SortFunc(input, byKeyID)
	if !slices.IsSortedFunc(input, byKeyID) ||
		!slices.Equal(input, []record{{1, "C"}, {2, "A"}, {2, "B"}}) {
		t.Fatal(input)
	}
	for _, tc := range []struct {
		key, index int
		found      bool
	}{{0, 0, false}, {2, 1, true}, {3, 3, false}} {
		i, found := slices.BinarySearchFunc(stable, tc.key,
			func(r record, key int) int { return cmp.Compare(r.key, key) })
		if i != tc.index || found != tc.found {
			t.Fatal(tc, i, found)
		}
	}
	x := []float64{2, math.NaN(), 1}
	slices.Sort(x)
	if !slices.IsSorted(x) || !math.IsNaN(x[0]) ||
		!math.IsNaN(slices.Min(x)) || !math.IsNaN(slices.Max(x)) {
		t.Fatal("NaN ordering and extrema", x)
	}
	if i, ok := slices.BinarySearch([]int{}, 2); i != 0 || ok {
		t.Fatal("empty search")
	}
}

func TestComparatorExtrema(t *testing.T) {
	x := []record{{2, "A"}, {1, "B"}, {1, "C"}, {2, "D"}}
	if got := slices.MinFunc(x, byKey); got != x[1] {
		t.Fatal("first minimal record", got)
	}
	if got := slices.MaxFunc(x, byKey); got != x[0] {
		t.Fatal("first maximal record", got)
	}
	for _, tc := range []struct {
		name string
		fn   func([]record, func(record, record) int) record
	}{
		{"min", slices.MinFunc[[]record, record]},
		{"max", slices.MaxFunc[[]record, record]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("empty extrema must panic")
				}
			}()
			_ = tc.fn(nil, byKey)
		})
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
