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
	for _, tc := range []struct {
		t              time.Time
		fixed, trimmed string
	}{
		{v, "12:04:05.120", "12:04:05.12"},
		{v.Truncate(time.Second), "12:04:05.000", "12:04:05"},
	} {
		if got := tc.t.Format("15:04:05.000"); got != tc.fixed {
			t.Error(got)
		}
		if got := tc.t.Format("15:04:05.999"); got != tc.trimmed {
			t.Error(got)
		}
	}
}

func TestUnpaddedLiteralDigits(t *testing.T) {
	v := time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)
	if got := v.Format("1st __2 002"); got != "3st  67 067" {
		t.Fatal(got)
	}
}

func appendTimestamp(dst []byte, t time.Time) []byte {
	dst = append(dst, "at="...)
	return t.UTC().AppendFormat(dst, time.RFC3339Nano)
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
