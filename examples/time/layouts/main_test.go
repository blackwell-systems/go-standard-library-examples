package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFractions(t *testing.T) {
	v := time.Date(2026, 3, 1, 12, 4, 5, 120000000, time.UTC)
	a, b := fractions(v)
	if a != "12:04:05.120" || b != "12:04:05.12" {
		t.Fatal(a, b)
	}
	a, b = fractions(v.Truncate(time.Second))
	if a != "12:04:05.000" || b != "12:04:05" {
		t.Fatal(a, b)
	}
}

func TestAppend(t *testing.T) {
	v := time.Date(2026, 3, 1, 12, 4, 5, 0, time.UTC)
	for _, capacity := range []int{7, 128} {
		dst := make([]byte, 7, capacity)
		copy(dst, "prefix ")
		got := appendTimestamp(dst, v)
		if string(got) != "prefix at=2026-03-01T12:04:05Z" {
			t.Fatal(string(got))
		}
	}
}

func TestLexicalCounterexample(t *testing.T) {
	a := time.Date(2026, 3, 1, 12, 4, 5, 0, time.UTC)
	b := a.Add(time.Nanosecond)
	if !a.Before(b) || a.Format(time.RFC3339Nano) <= b.Format(time.RFC3339Nano) {
		t.Fatal(a, b)
	}
}

func TestRFC1123Boundary(t *testing.T) {
	v := time.Date(2026, 3, 1, 12, 4, 5, 0, time.UTC)
	if !strings.HasSuffix(v.Format(time.RFC1123), " UTC") {
		t.Fatal(v.Format(time.RFC1123))
	}
	if _, err := time.Parse(time.RFC1123, "Sun, 1 Mar 2026 12:04:05 GMT"); err == nil {
		t.Fatal("unexpected single-digit day acceptance")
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
