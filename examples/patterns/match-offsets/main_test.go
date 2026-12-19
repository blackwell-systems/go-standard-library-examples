package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestOffsets(t *testing.T) {
	re := regexp.MustCompile("é")
	if !slices.Equal(re.FindStringIndex("aéz"), []int{1, 3}) {
		t.Fatal("UTF-8 byte offsets")
	}
	bad := regexp.MustCompile("\\x{FFFD}").FindIndex([]byte{0xff, 'a'})
	if !slices.Equal(bad, []int{0, 1}) {
		t.Fatal(bad)
	}
	if regexp.MustCompile("a").FindStringIndex("") != nil {
		t.Fatal("missing match")
	}
	if !slices.Equal(regexp.MustCompile("^$").FindIndex(nil), []int{0, 0}) {
		t.Fatal("empty match")
	}
}

func TestBorrowedByteMatch(t *testing.T) {
	// Pinned observation; Find need not return independent storage.
	input := []byte("aéz")
	match := regexp.MustCompile("é").Find(input)
	if len(match) != 2 || &match[0] != &input[1] {
		t.Fatal("pinned borrowed storage")
	}
	owned := slices.Clone(match)
	input[1] = 'x'
	if string(owned) != "é" || match[0] != 'x' {
		t.Fatal("copy or alias behavior")
	}
}

func TestFirstMatchFamilies(t *testing.T) {
	re := regexp.MustCompile("é")
	input := []byte("aéz")
	ok, err := regexp.Match("é", input)
	if err != nil || !ok || !re.Match(input) || !re.MatchString(string(input)) {
		t.Fatal("boolean match", err)
	}
	if string(re.Find(input)) != "é" || re.FindString(string(input)) != "é" ||
		!slices.Equal(re.FindIndex(input), []int{1, 3}) {
		t.Fatal("first match values or indexes")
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
