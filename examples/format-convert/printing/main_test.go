package main

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

func TestRepresentations(t *testing.T) {
	for _, tc := range []struct{ got, want string }{
		{directives(), "café:0007 |   ca|"},
		{dynamic(), " 12.00"},
		{string(appendRecord([]byte("event"), 7)), "event count=7\n"},
		{diagnostic("%d %s", 1), "1 %!s(MISSING)"},
		{diagnostic("%d", "x"), "%!d(string=x)"},
		{fmt.Sprintf("%.1s", "éa"), "é"},
		{fmt.Sprintf("%.1x", "éa"), "c3"},
	} {
		if tc.got != tc.want {
			t.Errorf("got %q; want %q", tc.got, tc.want)
		}
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write(p []byte) (int, error) {
	return 0, w.err
}

func TestDestinationError(t *testing.T) {
	failure := errors.New("output failed")
	if err := run(failingWriter{failure}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	var b bytes.Buffer
	n, err := fmt.Fprintf(&b, "%s", "é")
	if err != nil || n != 2 || b.String() != "é" {
		t.Fatal(n, err, b.String())
	}
}

func TestFamilies(t *testing.T) {
	var b bytes.Buffer
	if err := families(&b); err != nil {
		t.Fatal(err)
	}
	if got, want := b.String(), "\"count3 4\" \"count 3 4\\n\" \"count=03\"\n"; got != want {
		t.Fatalf("got %q; want %q", got, want)
	}
	if got := string(fmt.Appendln(fmt.Append(nil, "n=", 7), "ok")); got != "n=7ok\n" {
		t.Fatal(got)
	}
}
