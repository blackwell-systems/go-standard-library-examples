package main

import (
	"bufio"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestByteScanner(t *testing.T) {
	r := bufio.NewReader(strings.NewReader("\u00e9A"))
	if b, err := r.ReadByte(); b != 0xc3 || err != nil {
		t.Fatalf("first: %x %v", b, err)
	}
	if err := r.UnreadByte(); err != nil {
		t.Fatal(err)
	}
	if err := r.UnreadByte(); err != bufio.ErrInvalidUnreadByte {
		t.Fatalf("second unread: %v", err)
	}
	for _, want := range []byte{0xc3, 0xa9, 'A'} {
		if b, err := r.ReadByte(); b != want || err != nil {
			t.Fatalf("got %x %v, want %x", b, err, want)
		}
	}
	if _, err := r.ReadByte(); err != io.EOF {
		t.Fatalf("end: %v", err)
	}
}

func TestRuneScanner(t *testing.T) {
	r := strings.NewReader("\u00e9A")
	if ch, size, err := r.ReadRune(); ch != 'é' || size != 2 || err != nil {
		t.Fatalf("first: %U %d %v", ch, size, err)
	}
	if err := r.UnreadRune(); err != nil {
		t.Fatal(err)
	}
	if err := r.UnreadRune(); err == nil {
		t.Fatal("second unread succeeded")
	}
	if ch, size, err := r.ReadRune(); ch != 'é' || size != 2 || err != nil {
		t.Fatalf("repeat: %U %d %v", ch, size, err)
	}
	if ch, size, err := r.ReadRune(); ch != 'A' || size != 1 || err != nil {
		t.Fatalf("next: %U %d %v", ch, size, err)
	}
	if _, _, err := r.ReadRune(); err != io.EOF {
		t.Fatalf("end: %v", err)
	}
}

func TestMalformedRune(t *testing.T) {
	r := strings.NewReader("\xff\ufffd")
	for _, want := range []int{1, 3} {
		ch, size, err := r.ReadRune()
		if ch != utf8.RuneError || size != want || err != nil {
			t.Fatalf("got %U %d %v, want size %d", ch, size, err, want)
		}
	}
}
