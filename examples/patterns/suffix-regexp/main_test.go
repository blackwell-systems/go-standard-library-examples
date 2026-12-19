package main

import (
	"bytes"
	"index/suffixarray"
	"os"
	"reflect"
	"regexp"
	"testing"
)

func TestLiteralIndex(t *testing.T) {
	source := []byte("banana")
	idx := suffixarray.New(source)
	re := regexp.MustCompile("ana")
	if got := idx.FindAllIndex(re, -1); !reflect.DeepEqual(got, [][]int{{1, 4}}) {
		t.Fatal(got)
	}
	if idx.FindAllIndex(re, 0) != nil {
		t.Fatal("zero limit")
	}
}

// These assertions record pinned behavior, not a desired contract.
func TestPinnedIndexedDiscrepancies(t *testing.T) {
	source := []byte("ab")
	re := regexp.MustCompile("a|ab")
	re.Longest()
	if got := re.FindAllIndex(source, -1); !reflect.DeepEqual(got, [][]int{{0, 2}}) {
		t.Fatal(got)
	}
	if got := suffixarray.New(source).FindAllIndex(re, -1); !reflect.DeepEqual(got, [][]int{{0, 1}}) {
		t.Fatalf("pinned configuration loss changed: %v", got)
	}
	source = []byte("banana")
	re = regexp.MustCompile("^a$")
	if re.FindAllIndex(source, -1) != nil {
		t.Fatal("direct anchor semantics")
	}
	want := [][]int{{1, 2}, {3, 4}, {5, 6}}
	if got := suffixarray.New(source).FindAllIndex(re, -1); !reflect.DeepEqual(got, want) {
		t.Fatalf("pinned anchor discrepancy changed: %v", got)
	}
	source = []byte("ad ac")
	re = regexp.MustCompile("ab|ac")
	if got := re.FindAllIndex(source, -1); !reflect.DeepEqual(got, [][]int{{3, 5}}) {
		t.Fatal(got)
	}
	if got := suffixarray.New(source).FindAllIndex(re, -1); !reflect.DeepEqual(got, [][]int{{0, 5}}) {
		t.Fatalf("pinned span discrepancy changed: %v", got)
	}
}

func TestIndexedSelectionBoundaries(t *testing.T) {
	source := []byte("zabbzab")
	re := regexp.MustCompile("[ab]+")
	re.Longest()
	want := [][]int{{1, 4}, {5, 7}}
	if !reflect.DeepEqual(re.FindAllIndex(source, -1), want) ||
		!reflect.DeepEqual(suffixarray.New(source).FindAllIndex(re, -1), want) {
		t.Fatal("no-prefix control")
	}
	source = []byte("ab")
	posix := regexp.MustCompilePOSIX("a|ab")
	if !reflect.DeepEqual(posix.FindAllIndex(source, -1), [][]int{{0, 2}}) ||
		!reflect.DeepEqual(suffixarray.New(source).FindAllIndex(posix, -1),
			[][]int{{0, 1}}) {
		t.Fatal("pinned POSIX configuration loss")
	}
	source = []byte("a a a")
	got := suffixarray.New(source).FindAllIndex(regexp.MustCompile("a"), 1)
	if len(got) != 1 || len(got[0]) != 2 {
		t.Fatal(got)
	}
	start, end := got[0][0], got[0][1]
	if start < 0 || end > len(source) || end != start+1 ||
		string(source[start:end]) != "a" {
		t.Fatal(got)
	}
	// Do not require a bounded indexed result to be the first match.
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
