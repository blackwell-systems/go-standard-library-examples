package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestParticipation(t *testing.T) {
	re := regexp.MustCompile("^(?P<optional>a)?(?P<empty>b*)$")
	want := []int{0, 0, -1, -1, 0, 0}
	if !slices.Equal(re.FindStringSubmatchIndex(""), want) ||
		!slices.Equal(re.FindSubmatchIndex(nil), want) {
		t.Fatal("span participation")
	}
	if !slices.Equal(re.FindStringSubmatch(""), []string{"", "", ""}) {
		t.Fatal("string representation")
	}
	if re.NumSubexp() != 2 || re.SubexpIndex("empty") != 2 ||
		re.SubexpIndex("missing") != -1 {
		t.Fatal("group metadata")
	}
	dup := regexp.MustCompile("(?P<x>a)(?P<x>b)")
	if dup.SubexpIndex("x") != 1 {
		t.Fatal("first matching name")
	}
}

func TestMultibyteCaptureFigure(t *testing.T) {
	input := "aéz"
	re := regexp.MustCompile(
		"(?P<word>éz)(?P<digit>[0-9])?(?P<tail>!*)")
	want := []int{1, 4, 1, 4, -1, -1, 4, 4}
	spans := re.FindStringSubmatchIndex(input)
	if !slices.Equal(spans, want) ||
		!slices.Equal(re.FindSubmatchIndex([]byte(input)), want) {
		t.Fatal(spans)
	}
	if input[spans[2]:spans[3]] != "éz" ||
		input[spans[6]:spans[7]] != "" {
		t.Fatal("capture reconstruction")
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
