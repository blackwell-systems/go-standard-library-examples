package main

import (
	"bytes"
	"os"
	"regexp"
	"testing"
)

func TestSelection(t *testing.T) {
	first := regexp.MustCompile("a|ab")
	longest := first.Copy()
	longest.Longest()
	if first.FindString("ab") != "a" ||
		longest.FindString("ab") != "ab" ||
		regexp.MustCompilePOSIX("a|ab").FindString("ab") != "ab" {
		t.Fatal("selection or configuration")
	}
	if _, err := regexp.CompilePOSIX("(?:a)"); err == nil {
		t.Fatal("POSIX accepted Perl group")
	}
	prefix, complete := regexp.MustCompile("abc").LiteralPrefix()
	if prefix != "abc" || !complete {
		t.Fatal(prefix, complete)
	}
	prefix, complete = regexp.MustCompile("abc[0-9]").LiteralPrefix()
	if prefix != "abc" || complete {
		t.Fatal(prefix, complete)
	}
}

func TestEarliestStart(t *testing.T) {
	re := regexp.MustCompile("a|bbb")
	re.Longest()
	if got := re.FindString("abbb"); got != "a" {
		t.Fatal("length is compared only at the earliest start", got)
	}
	prefix, complete := regexp.MustCompile("[ab]c").LiteralPrefix()
	if prefix != "" || complete {
		t.Fatal(prefix, complete)
	}
	if got := regexp.MustCompile("a|ab").String(); got != "a|ab" {
		t.Fatal(got)
	}
}

func TestPOSIXAnchorsMatchLines(t *testing.T) {
	if regexp.MustCompile("^b$").MatchString("a\nb\nc") ||
		!regexp.MustCompilePOSIX("^b$").MatchString("a\nb\nc") {
		t.Fatal("anchors")
	}
	for _, pattern := range []string{`\Ab`, `b\z`, `\d`, `\pL`} {
		if _, err := regexp.CompilePOSIX(pattern); err == nil {
			t.Fatalf("POSIX accepted %q", pattern)
		}
	}
}

func TestLiteralPrefixIgnoresAnchors(t *testing.T) {
	prefix, complete := regexp.MustCompile("^abc$").LiteralPrefix()
	if prefix != "abc" || !complete {
		t.Fatal(prefix, complete)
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
