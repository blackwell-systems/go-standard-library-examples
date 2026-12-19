package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

type terminalReader struct {
	s   string
	err error
}

func (r *terminalReader) Read(p []byte) (int, error) {
	n := copy(p, r.s)
	r.s = r.s[n:]
	if r.s == "" {
		return n, r.err
	}
	return n, nil
}

type emptyReader struct{}

func (emptyReader) Read([]byte) (int, error) { return 0, nil }

func TestStream(t *testing.T) {
	var b bytes.Buffer
	if err := decodeStream(&b, &terminalReader{"A\xe2", io.EOF}); err != nil ||
		b.String() != "U+0041: 41\nU+FFFD: e2\n" {
		t.Fatal(b.String(), err)
	}
	b.Reset()
	failure := errors.New("transport")
	if err := decodeStream(&b, &terminalReader{"A\xe2", failure}); !errors.Is(err, failure) ||
		b.String() != "U+0041: 41\n" {
		t.Fatal(b.String(), err)
	}
	if err := decodeStream(io.Discard, emptyReader{}); err != io.ErrNoProgress {
		t.Fatal(err)
	}
	b.Reset()
	if err := decodeStream(&b, strings.NewReader("\U0001f600")); err != nil ||
		b.String() != "U+1F600: f0 9f 98 80\n" {
		t.Fatal(b.String(), err)
	}
	if utf8.FullRune([]byte{0xe2, 0x82}) ||
		!utf8.FullRune([]byte{0xff}) || !utf8.FullRuneInString("\xff") ||
		utf8.FullRuneInString("\xe2\x82") {
		t.Fatal("full rune versus valid rune")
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
