package main

import (
	"bytes"
	"cmp"
	"math"
	"os"
	"slices"
	"strconv"
	"testing"
)

func TestComparison(t *testing.T) {
	equal, order, cross := compare()
	if equal || order != -1 || !cross {
		t.Fatal(equal, order, cross)
	}
	if !slices.Equal([]int(nil), []int{}) ||
		slices.Compare([]int(nil), []int{}) != 0 {
		t.Fatal("empty sequences")
	}
	calls := 0
	equal = slices.EqualFunc([]int{1, 2}, []int{9, 2},
		func(a, b int) bool { calls++; return a == b })
	if equal || calls != 1 {
		t.Fatal("first mismatch", calls)
	}
	x := []int{4, 7, 7}
	if slices.Index(x, 7) != 1 || slices.Index(x, 8) != -1 ||
		!slices.Contains(x, 4) ||
		!slices.ContainsFunc(x, func(n int) bool { return n > 6 }) ||
		slices.IndexFunc(x, func(n int) bool { return n > 6 }) != 1 {
		t.Fatal("linear search")
	}
	if slices.CompareFunc([]int{2}, []string{"3"},
		func(n int, s string) int {
			return cmp.Compare(strconv.Itoa(n), s)
		}) >= 0 {
		t.Fatal("cross-type order")
	}
	nan := []float64{math.NaN()}
	if slices.Equal(nan, nan) || slices.Compare(nan, nan) != 0 {
		t.Fatal("equality and ordering differ")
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
