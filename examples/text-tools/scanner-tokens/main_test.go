package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"text/scanner"
)

func TestTokenKinds(t *testing.T) {
	var s scanner.Scanner
	s.Init(strings.NewReader("item -12 1.5 'x' \"hi\" `raw` // ignored\n+"))
	want := []struct {
		kind rune
		text string
	}{
		{scanner.Ident, "item"},
		{'-', "-"},
		{scanner.Int, "12"},
		{scanner.Float, "1.5"},
		{scanner.Char, "'x'"},
		{scanner.String, "\"hi\""},
		{scanner.RawString, "`raw`"},
		{'+', "+"},
	}
	for _, x := range want {
		if got := s.Scan(); got != x.kind || s.TokenText() != x.text {
			t.Fatalf("kind=%s text=%q, want %s %q",
				scanner.TokenString(got), s.TokenText(),
				scanner.TokenString(x.kind), x.text)
		}
	}
	if s.Scan() != scanner.EOF || s.ErrorCount != 0 {
		t.Fatal("expected clean EOF")
	}
}

func TestRetainedToken(t *testing.T) {
	long := strings.Repeat("a", 3000)
	var s scanner.Scanner
	s.Init(strings.NewReader(long + " next"))
	if s.Scan() != scanner.Ident {
		t.Fatal("expected identifier")
	}
	first := s.TokenText()
	if first != long || s.TokenText() != first {
		t.Fatal("long token or repeated TokenText")
	}
	if s.Scan() != scanner.Ident || s.TokenText() != "next" {
		t.Fatal("second identifier")
	}
	if first != long {
		t.Fatal("retained token changed")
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
