package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"text/scanner"
)

func TestModes(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode uint
		want []rune
	}{
		{"comments", scanner.ScanComments, []rune{scanner.Comment}},
		{"skip", scanner.ScanComments | scanner.SkipComments, nil},
		{"skip-without-scan", scanner.SkipComments, []rune{'/', '/', 'x'}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s scanner.Scanner
			s.Init(strings.NewReader("//x"))
			s.Mode = tc.mode
			for _, want := range tc.want {
				if got := s.Scan(); got != want {
					t.Fatalf("got %s want %s", scanner.TokenString(got), scanner.TokenString(want))
				}
			}
			if s.Scan() != scanner.EOF || s.ErrorCount != 0 {
				t.Fatal("unexpected token or diagnostic")
			}
		})
	}
	var s scanner.Scanner
	s.Init(strings.NewReader("12 1.5"))
	s.Mode = scanner.ScanFloats
	if s.Scan() != scanner.Int || s.Scan() != scanner.Float ||
		s.Scan() != scanner.EOF || s.ErrorCount != 0 {
		t.Fatal("ScanFloats includes integer recognition")
	}
}

func TestReinitializePolicy(t *testing.T) {
	var s scanner.Scanner
	configure(&s, strings.NewReader("α-2\n"))
	s.Filename = "old"
	s.Error = func(*scanner.Scanner, string) {}
	s.ErrorCount = 2
	if s.Scan() != scanner.Ident || s.TokenText() != "α-2" ||
		s.Scan() != '\n' {
		t.Fatal("custom identifier or newline")
	}
	// T17-1: documented resets plus pinned retained fields.
	s.Init(strings.NewReader("a-b\n"))
	if s.Mode != scanner.GoTokens || s.Whitespace != scanner.GoWhitespace ||
		s.Error != nil || s.ErrorCount != 0 || s.Position.IsValid() {
		t.Fatal("Init reset")
	}
	if s.Filename != "old" || s.IsIdentRune == nil ||
		s.Scan() != scanner.Ident || s.TokenText() != "a-b" {
		t.Fatal("pinned retained configuration")
	}
	s.Init(strings.NewReader("a-b"))
	s.Filename = "new"
	s.IsIdentRune = nil
	if s.Scan() != scanner.Ident || s.TokenText() != "a" ||
		s.Scan() != '-' || s.Scan() != scanner.Ident ||
		s.TokenText() != "b" {
		t.Fatal("explicitly restored default identifier policy")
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
