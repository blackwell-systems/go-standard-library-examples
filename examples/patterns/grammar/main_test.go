package main

import (
	"bytes"
	"os"
	"regexp"
	"testing"
)

func TestGrammar(t *testing.T) {
	for _, pattern := range []string{"(?=a)", "(a)\\1", "\\C", "a{1001}"} {
		if _, err := regexp.Compile(pattern); err == nil {
			t.Fatalf("accepted %q", pattern)
		}
	}
	for _, pattern := range []string{"\\d+", "(?m)^x$", "(?i)ABC", "(?s)a.b"} {
		if _, err := regexp.Compile(pattern); err != nil {
			t.Fatal(err)
		}
	}
	re := regexp.MustCompile("^" + regexp.QuoteMeta("a+b") + "$")
	if !re.MatchString("a+b") || re.MatchString("aaab") {
		t.Fatal("literal interpolation")
	}
	if regexp.MustCompile("a+?").FindString("aaa") != "a" {
		t.Fatal("reluctant quantifier")
	}
	if regexp.MustCompile("^x$").MatchString("x\ny") ||
		!regexp.MustCompile("(?m)^x$").MatchString("x\ny") {
		t.Fatal("multiline anchor")
	}
}

func TestMustCompile(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	regexp.MustCompile("(")
}

func TestLiteralLayersAndFlags(t *testing.T) {
	raw := `\d+`
	interpreted := "\\d+"
	if raw != interpreted || !regexp.MustCompile(raw).MatchString("12") {
		t.Fatal("equivalent pattern spellings")
	}
	for _, tc := range []struct {
		pattern, input string
		want           bool
	}{
		{"^abc$", "ABC", false},
		{"(?i)^abc$", "ABC", true},
		{"^a.b$", "a\nb", false},
		{"(?s)^a.b$", "a\nb", true},
		{"^\\w+$", "é", false},
		{"^\\p{L}+$", "é", true},
		{"^é$", "e\u0301", false},
		{"\\bé\\b", "é", false},
	} {
		got, err := regexp.MatchString(tc.pattern, tc.input)
		if err != nil || got != tc.want {
			t.Fatalf("%q on %q: %t %v", tc.pattern, tc.input, got, err)
		}
	}
}

func TestContinuationFigure(t *testing.T) {
	re := regexp.MustCompile("^(a|ab)c$")
	if !re.MatchString("ac") || !re.MatchString("abc") ||
		re.MatchString("abbc") || re.MatchString("ab") {
		t.Fatal("continuation figure")
	}
}

func TestFoldingReachesBeyondASCII(t *testing.T) {
	for _, pattern := range []string{`(?i)^[a-z]+$`, `(?i)^\w+$`} {
		re := regexp.MustCompile(pattern)
		if !re.MatchString("\u212a") || !re.MatchString("\u017f") {
			t.Fatal(pattern)
		}
	}
	if regexp.MustCompile(`^\w+$`).MatchString("\u212a") {
		t.Fatal("unfolded word class is ASCII")
	}
	if _, err := regexp.Compile("a\xff"); err == nil {
		t.Fatal("invalid UTF-8 pattern")
	}
	if _, err := regexp.Compile("(a{100}){11}"); err == nil {
		t.Fatal("nested repetition above 1000")
	}
	if regexp.MustCompile("^a$").MatchString("a\n") {
		t.Fatal("$ must not match before a final newline")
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
