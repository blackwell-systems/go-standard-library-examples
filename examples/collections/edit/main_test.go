package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestEdits(t *testing.T) {
	a, b, c := 1, 2, 3
	original := []*int{&a, &b, &c}
	got := slices.Delete(original, 1, 2)
	if !slices.Equal(got, []*int{&a, &c}) || original[2] != nil {
		t.Fatal("delete and tail clearing")
	}
	original = []*int{&a, &b, &c}
	got = slices.Replace(original, 0, 2, &c)
	if !slices.Equal(got, []*int{&c, &c}) || original[2] != nil {
		t.Fatal("replace and tail clearing")
	}
	original = []*int{&a, &b, &c}
	got = slices.DeleteFunc(original, func(p *int) bool { return *p != 2 })
	if !slices.Equal(got, []*int{&b}) ||
		original[1] != nil || original[2] != nil {
		t.Fatal("delete predicate and tail clearing")
	}
	if !slices.Equal(slices.Compact([]int{1, 1, 2, 1}), []int{1, 2, 1}) {
		t.Fatal("adjacent runs only")
	}
	s := []int{1, 2, 3}
	want := slices.Clone(s)
	gotInts := slices.Insert(s, 1, s...)
	if !slices.Equal(gotInts, []int{1, 1, 2, 3, 2, 3}) ||
		!slices.Equal(want, []int{1, 2, 3}) {
		t.Fatal("overlapping insert", gotInts)
	}
	s = []int{1, 2, 3, 4}
	gotInts = slices.Replace(s, 0, 2, s[2:]...)
	if !slices.Equal(gotInts, []int{3, 4, 3, 4}) {
		t.Fatal("overlapping replace", gotInts)
	}
	slices.Reverse(gotInts)
	if !slices.Equal(gotInts, []int{4, 3, 4, 3}) {
		t.Fatal("reverse", gotInts)
	}
}

func TestInvalidDelete(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("invalid bounds must panic")
		}
	}()
	_ = slices.Delete([]int{1}, 0, 2)
}

func TestCompactFunc(t *testing.T) {
	type entry struct {
		key int
		id  string
	}
	a, b, c, d := &entry{1, "A"}, &entry{1, "B"}, &entry{2, "C"}, &entry{1, "D"}
	items := []*entry{a, b, c, d}
	got := slices.CompactFunc(items, func(x, y *entry) bool {
		return x.key == y.key
	})
	if !slices.Equal(got, []*entry{a, c, d}) || items[3] != nil {
		t.Fatal("first of each adjacent run, clear obsolete tail", got)
	}
	var empty []*entry
	if slices.CompactFunc(empty, func(x, y *entry) bool { return x.key == y.key }) != nil {
		t.Fatal("nilness")
	}
}

func TestOverlappingInsertWithCapacity(t *testing.T) {
	s := make([]int, 3, 6)
	copy(s, []int{1, 2, 3})
	got := slices.Insert(s, 1, s...)
	if !slices.Equal(got, []int{1, 1, 2, 3, 2, 3}) ||
		&got[0] != &s[0] || !slices.Equal(s, []int{1, 1, 2}) {
		t.Fatal(got, s)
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
