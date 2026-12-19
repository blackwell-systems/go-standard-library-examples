package main

import (
	"bytes"
	"maps"
	"math"
	"os"
	"slices"
	"testing"
)

func TestMapOperations(t *testing.T) {
	a, b := shallow()
	if a != 7 || b != 9 {
		t.Fatal(a, b)
	}
	var empty map[string]int
	if !maps.Equal(empty, map[string]int{}) || maps.Clone(empty) != nil {
		t.Fatal("nil and empty")
	}
	if !maps.EqualFunc(map[string][]int{"a": {1}},
		map[string][]int{"a": {1}}, slices.Equal[[]int, int]) {
		t.Fatal("value callback")
	}
	dst := map[string]int{"a": 1}
	maps.Copy(dst, map[string]int{"a": 2, "b": 3})
	if !maps.Equal(dst, map[string]int{"a": 2, "b": 3}) {
		t.Fatal(dst)
	}
	maps.DeleteFunc(dst, func(_ string, v int) bool { return v == 2 })
	if !maps.Equal(dst, map[string]int{"b": 3}) {
		t.Fatal(dst)
	}
	maps.Copy(empty, map[string]int{})
}

func TestNilDestination(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("assignment to nil map must panic")
		}
	}()
	var dst map[string]int
	maps.Copy(dst, map[string]int{"x": 1})
}

func TestNonreflexiveValuesAndKeys(t *testing.T) {
	nan := math.NaN()
	values := map[string]float64{"x": nan}
	if maps.Equal(values, values) {
		t.Fatal("NaN values are not equal to themselves")
	}
	if !maps.EqualFunc(values, values, func(a, b float64) bool {
		return a == b || math.IsNaN(a) && math.IsNaN(b)
	}) {
		t.Fatal("custom value equality")
	}
	keys := map[float64]int{nan: 1}
	if maps.Equal(keys, keys) || maps.EqualFunc(keys, keys, func(a, b int) bool {
		return a == b
	}) {
		t.Fatal("value comparison cannot repair nonreflexive key lookup")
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
