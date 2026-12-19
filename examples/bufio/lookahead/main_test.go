package main

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestPeekDiscard(t *testing.T) {
	r := bufio.NewReaderSize(strings.NewReader("abcdefghijklmnopq"), 16)
	if _, err := r.Peek(-1); err != bufio.ErrNegativeCount {
		t.Fatal(err)
	}
	if n, err := r.Discard(-1); n != 0 || err != bufio.ErrNegativeCount {
		t.Fatal(n, err)
	}
	p, err := r.Peek(17)
	if len(p) != 16 || err != bufio.ErrBufferFull {
		t.Fatal(len(p), err)
	}
	saved := bytes.Clone(p)
	if n, err := r.Discard(16); n != 16 || err != nil {
		t.Fatal(n, err)
	}
	if p, err := r.Peek(2); string(p) != "q" || err != io.EOF {
		t.Fatal(string(p), err)
	}
	if n, err := r.Discard(2); n != 1 || err != io.EOF {
		t.Fatal(n, err)
	}
	if string(saved) != "abcdefghijklmnop" {
		t.Fatal(string(saved))
	}
}

func TestUnread(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("aé\xff"))
	if b, err := r.ReadByte(); b != 'a' || err != nil {
		t.Fatal(b, err)
	}
	if err := r.UnreadByte(); err != nil {
		t.Fatal(err)
	}
	if err := r.UnreadByte(); err != bufio.ErrInvalidUnreadByte {
		t.Fatal(err)
	}
	if b, err := r.ReadByte(); b != 'a' || err != nil {
		t.Fatal(b, err)
	}
	if err := r.UnreadRune(); err != bufio.ErrInvalidUnreadRune {
		t.Fatal(err)
	}
	if got, n, err := r.ReadRune(); got != 'é' || n != 2 || err != nil {
		t.Fatal(got, n, err)
	}
	if err := r.UnreadRune(); err != nil {
		t.Fatal(err)
	}
	if got, n, err := r.ReadRune(); got != 'é' || n != 2 || err != nil {
		t.Fatal(got, n, err)
	}
	if _, err := r.Peek(1); err != nil {
		t.Fatal(err)
	}
	if err := r.UnreadRune(); err != bufio.ErrInvalidUnreadRune {
		t.Fatal(err)
	}
	if err := r.UnreadByte(); err != bufio.ErrInvalidUnreadByte {
		t.Fatal(err)
	}
	if got, n, err := r.ReadRune(); got != '\uFFFD' || n != 1 || err != nil {
		t.Fatal(got, n, err)
	}
}
