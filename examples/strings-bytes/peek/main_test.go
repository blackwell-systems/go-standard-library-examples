package main

import (
	"bytes"
	"io"
	"testing"
)

func TestViews(t *testing.T) {
	b := bytes.NewBufferString("hello world")
	first := b.Next(5)
	if first = append(first, "XX"...); b.String() != "XXorld" {
		t.Fatalf("%q after append to %q", b.String(), first)
	}
}

func TestUnread(t *testing.T) {
	b := bytes.NewBufferString("\u00e9")
	b.ReadRune()
	if err := b.UnreadByte(); err != nil || b.Len() != 1 {
		t.Fatal("byte within a rune", err, b.Len())
	}
	b = bytes.NewBufferString("ab")
	if s, err := b.ReadString('\n'); s != "ab" || err != io.EOF {
		t.Fatal(s, err)
	}
	if err := b.UnreadByte(); err != nil || b.String() != "b" {
		t.Fatal("after ReadString at EOF", err, b.String())
	}
}
