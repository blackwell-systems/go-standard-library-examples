package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"text/scanner"
)

func TestBOMCoordinates(t *testing.T) {
	// F55-2: coordinates in the pinned implementation count the BOM.
	for _, tc := range []struct {
		prefix string
		offset int
		column int
	}{
		{"", 0, 1},
		{"\ufeff", 3, 2},
	} {
		var s scanner.Scanner
		s.Init(strings.NewReader(tc.prefix + "ab cd"))
		for i, want := range []string{"ab", "cd"} {
			if s.Scan() != scanner.Ident || s.TokenText() != want {
				t.Fatal("unexpected token", s.TokenText())
			}
			p := s.Position
			if p.Offset != tc.offset+3*i || p.Column != tc.column+3*i || p.Line != 1 {
				t.Fatalf("prefix=%q token=%q position=%+v", tc.prefix, want, p)
			}
		}
		if s.Scan() != scanner.EOF || s.ErrorCount != 0 {
			t.Fatal("expected clean EOF")
		}
	}
}

func TestLookahead(t *testing.T) {
	var s scanner.Scanner
	s.Init(strings.NewReader("α+\nβ"))
	s.Filename = "input"
	if s.Peek() != 'α' || s.Peek() != 'α' {
		t.Fatal("peek consumed input")
	}
	if p := s.Pos(); p.Offset != 0 || p.Line != 1 || p.Column != 1 {
		t.Fatal(p)
	}
	if s.Scan() != scanner.Ident || s.TokenText() != "α" {
		t.Fatal("first token")
	}
	if !s.Position.IsValid() || s.Position.String() != "input:1:1" {
		t.Fatal(s.Position)
	}
	if p := s.Pos(); p.Offset != 2 || p.Column != 2 || p.Line != 1 {
		t.Fatal(p)
	}
	if s.Next() != '+' || s.Position.IsValid() || s.TokenText() != "" {
		t.Fatal("Next must invalidate token state")
	}
	if s.Peek() != '\n' || s.Scan() != scanner.Ident || s.TokenText() != "β" {
		t.Fatal("second token")
	}
	if p := s.Position; p.Offset != 4 || p.Line != 2 || p.Column != 1 {
		t.Fatal(p)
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
