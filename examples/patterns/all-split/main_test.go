package main

import (
	"bytes"
	"os"
	"reflect"
	"regexp"
	"slices"
	"testing"
)

func TestAll(t *testing.T) {
	re := regexp.MustCompile("a*")
	want := [][]int{{0, 1}, {2, 2}}
	if !reflect.DeepEqual(re.FindAllStringIndex("ab", -1), want) ||
		!reflect.DeepEqual(re.FindAllIndex([]byte("ab"), -1), want) {
		t.Fatal("empty match adjacency")
	}
	if re.FindAllStringIndex("ab", 0) != nil ||
		!reflect.DeepEqual(re.FindAllStringIndex("ab", 1), want[:1]) {
		t.Fatal("result limits")
	}
	capture := regexp.MustCompile("(a)")
	if !reflect.DeepEqual(capture.FindAllStringSubmatch("aba", -1),
		[][]string{{"a", "a"}, {"a", "a"}}) {
		t.Fatal("repeated captures")
	}
	got := regexp.MustCompile("aa").FindAllStringIndex("aaa", -1)
	if !reflect.DeepEqual(got, [][]int{{0, 2}}) {
		t.Fatal(got)
	}
}

func TestSplit(t *testing.T) {
	sep := regexp.MustCompile("[:,]")
	if !slices.Equal(sep.Split("a:b,c", 2), []string{"a", "b,c"}) {
		t.Fatal("unsplit remainder")
	}
	if sep.Split("a:b,c", 0) != nil ||
		!slices.Equal(sep.Split("a:b,c", -1), []string{"a", "b", "c"}) {
		t.Fatal("split limits")
	}
	if !slices.Equal(regexp.MustCompile("").Split("éz", -1), []string{"é", "z"}) {
		t.Fatal("UTF-8 split")
	}
}

func TestResultFamilies(t *testing.T) {
	re := regexp.MustCompile("(a)")
	input := []byte("aba")
	stringsWant := []string{"a", "a"}
	bytesWant := [][]byte{{'a'}, {'a'}}
	indexWant := [][]int{{0, 1, 0, 1}, {2, 3, 2, 3}}
	if !slices.Equal(re.FindAllString(string(input), -1), stringsWant) ||
		!reflect.DeepEqual(re.FindAll(input, -1), bytesWant) {
		t.Fatal("all value results")
	}
	if !reflect.DeepEqual(re.FindAllSubmatch(input, -1),
		[][][]byte{bytesWant, bytesWant}) {
		t.Fatal("all byte captures")
	}
	if !reflect.DeepEqual(re.FindAllSubmatchIndex(input, -1), indexWant) ||
		!reflect.DeepEqual(re.FindAllStringSubmatchIndex(
			string(input), -1), indexWant) {
		t.Fatal("all capture spans")
	}
	if !reflect.DeepEqual(regexp.MustCompile("").FindAllStringIndex(
		"éz", -1), [][]int{{0, 0}, {2, 2}, {3, 3}}) {
		t.Fatal("empty-match progress follows rune boundaries")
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
