package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
	"time"
)

func TestInstantKeys(t *testing.T) {
	a := time.Unix(0, 0).UTC()
	b := a.In(time.FixedZone("west", -3600))
	if a == b || !a.Equal(b) || a.Compare(b) != 0 ||
		a.Before(b) || a.After(b) || a.UTC() != b.UTC() {
		t.Fatal(a, b)
	}
	if a.Compare(a.Add(time.Second)) != -1 ||
		a.Compare(a.Add(-time.Second)) != 1 {
		t.Fatal("compare signs")
	}
}

func TestMonotonicKey(t *testing.T) {
	a := time.Now()
	b := a.Round(0)
	if !a.Equal(b) || a.Compare(b) != 0 || a.UTC() != b.UTC() {
		t.Fatal(a, b)
	}
}

func ordered(instants []time.Time) []time.Time {
	out := slices.Clone(instants)
	slices.SortStableFunc(out, func(a, b time.Time) int {
		return a.UTC().Compare(b.UTC())
	})
	return out
}

func TestStableOrder(t *testing.T) {
	a := time.Unix(0, 0).UTC()
	b := a.In(time.FixedZone("east", 3600))
	c := a.Add(time.Second)
	input := []time.Time{c, b, a}
	out := ordered(input)
	if out[0] != b || out[1] != a || out[2] != c || input[0] != c {
		t.Fatal(input, out)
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
