package main

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
	"text/scanner"
	"unicode/utf8"
)

func TestLexicalVersusValueValidation(t *testing.T) {
	for _, tc := range []struct {
		input string
		valid bool
	}{
		{`"\x41"`, true},
		{`"\uD800"`, false},
		{`"\U00110000"`, false},
		{`"\400"`, false},
		{`'\uD800'`, false},
	} {
		if n, valid := validateLiteral(tc.input); n != 0 || valid != tc.valid {
			t.Fatalf("%q: %d %t", tc.input, n, valid)
		}
	}
}

func TestDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		input string
		kind  rune
		count int
	}{
		{"\xff", utf8.RuneError, 1},
		{"\uFFFD", utf8.RuneError, 0},
		{"\x00", 0, 1},
		{"1e+", scanner.Float, 1},
		{"\"oops", scanner.String, 1},
		{"/* unfinished", scanner.EOF, 1},
	} {
		var s scanner.Scanner
		s.Init(strings.NewReader(tc.input))
		var messages []string
		s.Error = func(s *scanner.Scanner, msg string) {
			messages = append(messages, msg)
			_ = s.TokenText() // valid during the callback; may be partial
		}
		tok := s.Scan()
		if tok != tc.kind {
			t.Fatalf("%q: got %s", tc.input, scanner.TokenString(tok))
		}
		if tok == utf8.RuneError && s.TokenText() != tc.input {
			t.Fatal("raw token bytes lost")
		}
		for tok != scanner.EOF {
			tok = s.Scan()
		}
		if s.ErrorCount != tc.count || len(messages) != tc.count {
			t.Fatalf("%q: diagnostics=%v count=%d", tc.input, messages, s.ErrorCount)
		}
	}
}

type failedReader struct{}

func (failedReader) Read([]byte) (int, error) {
	return 0, errors.New("source failed")
}

func TestReadError(t *testing.T) {
	var s scanner.Scanner
	s.Init(failedReader{})
	var messages []string
	s.Error = func(_ *scanner.Scanner, msg string) {
		messages = append(messages, msg)
	}
	if s.Scan() != scanner.EOF || s.ErrorCount != 1 ||
		len(messages) != 1 || messages[0] != "source failed" {
		t.Fatal(s.ErrorCount, messages)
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
