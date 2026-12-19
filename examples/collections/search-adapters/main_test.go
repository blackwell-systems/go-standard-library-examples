package main

import (
	"bytes"
	"cmp"
	"math"
	"os"
	"slices"
	"sort"
	"testing"
)

type descending []int

func (d descending) Len() int           { return len(d) }
func (d descending) Less(i, j int) bool { return d[i] > d[j] }
func (d descending) Swap(i, j int)      { d[i], d[j] = d[j], d[i] }

func locate(x []int, target int) (int, bool, int, bool) {
	i, found := sort.Find(len(x),
		func(i int) int { return cmp.Compare(target, x[i]) })
	j, exists := slices.BinarySearchFunc(x, target, cmp.Compare[int])
	return i, found, j, exists
}

func TestWorkers(t *testing.T) {
	for _, tc := range []struct {
		jobs, perWorker, limit, count int
		ok                            bool
	}{{100, 8, 20, 13, true}, {100, 5, 20, 20, true}, {100, 4, 20, 21, false},
		{0, 1, 5, 1, true}, {1, 1, 0, 1, false}} {
		count, ok := workers(tc.jobs, tc.perWorker, tc.limit)
		if count != tc.count || ok != tc.ok {
			t.Fatal(tc, count, ok)
		}
	}
}

func TestSearch(t *testing.T) {
	x := []int{1, 3, 3, 5}
	for _, tc := range []struct {
		key, index int
		found      bool
	}{{0, 0, false}, {3, 1, true}, {4, 3, false}, {8, 4, false}} {
		i, ok, j, exists := locate(x, tc.key)
		if i != tc.index || j != i || ok != tc.found || exists != ok ||
			sort.Search(len(x), func(i int) bool { return x[i] >= tc.key }) != i ||
			sort.SearchInts(x, tc.key) != i {
			t.Fatal(tc, i, ok, j, exists)
		}
	}
	i, ok, j, exists := locate(nil, 1)
	if i != 0 || j != 0 || ok || exists {
		t.Fatal("empty search")
	}
	d := descending{2, 1, 3, 3}
	sort.Stable(d)
	if !sort.IsSorted(d) || !slices.Equal(d, descending{3, 3, 2, 1}) {
		t.Fatal(d)
	}
	if i := sort.Search(len(d), func(i int) bool { return d[i] <= 2 }); i != 2 {
		t.Fatal(i)
	}
}

func TestLegacyTypedAdapters(t *testing.T) {
	ints := []int{3, 1, 3, 2}
	sort.Ints(ints)
	if !sort.IntsAreSorted(ints) || !slices.Equal(ints, []int{1, 2, 3, 3}) ||
		sort.IntSlice(ints).Search(3) != 2 || sort.SearchInts(ints, 3) != 2 {
		t.Fatal(ints)
	}
	floats := []float64{3, math.NaN(), 2, 2}
	sort.Float64s(floats)
	if !sort.Float64sAreSorted(floats) || !math.IsNaN(floats[0]) ||
		!slices.Equal(floats[1:], []float64{2, 2, 3}) ||
		sort.Float64Slice(floats).Search(2) != 1 || sort.SearchFloat64s(floats, 2) != 1 {
		t.Fatal(floats)
	}
	words := []string{"z", "a", "b", "b"}
	sort.Strings(words)
	if !sort.StringsAreSorted(words) || !slices.Equal(words, []string{"a", "b", "b", "z"}) ||
		sort.StringSlice(words).Search("b") != 1 || sort.SearchStrings(words, "b") != 1 {
		t.Fatal(words)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ints)))
	if !slices.Equal(ints, []int{3, 3, 2, 1}) {
		t.Fatal(ints)
	}
}

func TestReflectionSort(t *testing.T) {
	type entry struct {
		key int
		id  string
	}
	x := []entry{{2, "B"}, {1, "C"}, {2, "A"}}
	sort.SliceStable(x, func(i, j int) bool { return x[i].key < x[j].key })
	if !slices.Equal(x, []entry{{1, "C"}, {2, "B"}, {2, "A"}}) {
		t.Fatal(x)
	}
	less := func(i, j int) bool {
		if x[i].key != x[j].key {
			return x[i].key < x[j].key
		}
		return x[i].id < x[j].id
	}
	if sort.SliceIsSorted(x, less) {
		t.Fatal("secondary order not sorted")
	}
	sort.Slice(x, less)
	if !sort.SliceIsSorted(x, less) ||
		!slices.Equal(x, []entry{{1, "C"}, {2, "A"}, {2, "B"}}) {
		t.Fatal(x)
	}
}

func TestReflectionNonSlice(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("non-slice argument must panic")
		}
	}()
	sort.Slice(42, func(i, j int) bool { return false })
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
