package main

import (
	"bytes"
	"os"
	"regexp"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	re := regexp.MustCompilePOSIX("a|ab")
	data, err := re.AppendText([]byte("prefix:"))
	if err != nil || string(data) != "prefix:a|ab" {
		t.Fatalf("%q %v", data, err)
	}
	var decoded regexp.Regexp
	if err := decoded.UnmarshalText(data[len("prefix:"):]); err != nil {
		t.Fatal(err)
	}
	if decoded.FindString("ab") != "a" || re.FindString("ab") != "ab" {
		t.Fatal("pattern text does not preserve selection configuration")
	}
	decoded.Longest()
	if decoded.FindString("ab") != "ab" {
		t.Fatal("reapply application selection policy")
	}
	if err := decoded.UnmarshalText([]byte("(")); err == nil {
		t.Fatal("invalid serialized pattern")
	}
}

func TestUnmarshalResetsLongest(t *testing.T) {
	var re regexp.Regexp
	re.Longest()
	if err := re.UnmarshalText([]byte("a|ab")); err != nil {
		t.Fatal(err)
	}
	if re.FindString("ab") != "a" {
		t.Fatal("UnmarshalText keeps Longest")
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
