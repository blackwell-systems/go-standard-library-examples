package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"testing"
)

func TestExpansion(t *testing.T) {
	re := regexp.MustCompile("(?P<key>[a-z]+)=(\\d+)")
	input := "port=42"
	for _, tc := range []struct{ template, want string }{
		{"${key}:$2", "port:42"},
		{"$2x", ""},
		{"${2}x", "42x"},
		{"$$", "$"},
		{"$missing", ""},
	} {
		if got := re.ReplaceAllString(input, tc.template); got != tc.want {
			t.Fatalf("%q: %q", tc.template, got)
		}
		got := re.ReplaceAll([]byte(input), []byte(tc.template))
		if string(got) != tc.want {
			t.Fatal(string(got))
		}
	}
	match := re.FindStringSubmatchIndex(input)
	got := re.ExpandString([]byte("prefix:"), "$2", input, match)
	if !slices.Equal(got, []byte("prefix:42")) {
		t.Fatal(string(got))
	}
	callback := re.ReplaceAllStringFunc(input, func(string) string { return "$2" })
	if callback != "$2" || re.ReplaceAllLiteralString(input, "$2") != "$2" {
		t.Fatal("literal or callback expansion")
	}
}

func TestByteReplacement(t *testing.T) {
	re := regexp.MustCompile("(?P<key>[a-z]+)=(\\d+)")
	input := []byte("port=42")
	if got := re.ReplaceAllLiteral(input, []byte("$2")); string(got) != "$2" {
		t.Fatal(string(got))
	}
	got := re.ReplaceAllFunc(input, func([]byte) []byte { return []byte("$2") })
	if string(got) != "$2" {
		t.Fatal(string(got))
	}
	match := re.FindSubmatchIndex(input)
	got = re.Expand([]byte("prefix:"), []byte("$2"), input, match)
	if string(got) != "prefix:42" {
		t.Fatal(string(got))
	}
	optional := regexp.MustCompile("(a)?b")
	if got := optional.ReplaceAllString("b", "[$1]"); got != "[]" {
		t.Fatal(got)
	}
}

func TestRewritePorts(t *testing.T) {
	got, err := rewritePorts("a web=80; api=8080 z")
	if err != nil || got != "a web:80; api:8080 z" {
		t.Fatal(got, err)
	}
	if got, err := rewritePorts("web=80 api=65536"); err == nil || got != "" {
		t.Fatal(got, err)
	}
	if got, err := rewritePorts("none"); err != nil || got != "none" {
		t.Fatal(got, err)
	}
}

func TestCallbackAppendOverwritesSource(t *testing.T) {
	src := []byte("port=42;")
	setting.ReplaceAllFunc(src, func(b []byte) []byte { return append(b, '!') })
	if string(src) != "port=42!" {
		t.Fatalf("%q", src)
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
