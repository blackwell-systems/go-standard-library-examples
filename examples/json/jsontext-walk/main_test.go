package main

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

func TestCloneAndSkip(t *testing.T) {
	d := jsontext.NewDecoder(strings.NewReader(`[{"n":1},2,3]`))
	if tok, err := d.ReadToken(); err != nil || tok.Kind() != jsontext.KindBeginArray {
		t.Fatal(tok, err)
	}
	first, err := firstValue(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SkipValue(); err != nil {
		t.Fatal(err)
	}
	if d.PeekKind() != jsontext.KindNumber {
		t.Fatal(d.PeekKind())
	}
	tok, err := d.ReadToken()
	if err != nil {
		t.Fatal(err)
	}
	n, err := tok.Int()
	if err != nil || n != 3 || string(first) != `{"n":1}` {
		t.Fatal(n, string(first), err)
	}
	if tok, err := d.ReadToken(); err != nil || tok.Kind() != jsontext.KindEndArray {
		t.Fatal(tok, err)
	}
	if _, err := d.ReadToken(); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestPointer(t *testing.T) {
	p := jsontext.Pointer("/a~1b/m~0n/1")
	if !p.IsValid() || p.LastToken() != "1" ||
		p.Parent() != "/a~1b/m~0n" {
		t.Fatal(p)
	}
}

func TestStackAndUnread(t *testing.T) {
	d := jsontext.NewDecoder(strings.NewReader(`{"a/b":[1,2]}`))
	for range 4 {
		if _, err := d.ReadToken(); err != nil {
			t.Fatal(err)
		}
	}
	kind, length := d.StackIndex(2)
	if d.StackDepth() != 2 || kind != jsontext.KindBeginArray ||
		length != 1 || d.StackPointer() != "/a~1b/0" {
		t.Fatal(kind, length, d.StackDepth(), d.StackPointer())
	}
	src := strings.NewReader("1 2")
	d.Reset(src)
	if _, err := d.ReadValue(); err != nil {
		t.Fatal(err)
	}
	tail, err := io.ReadAll(io.MultiReader(bytes.NewReader(d.UnreadBuffer()), src))
	if err != nil || string(tail) != " 2" {
		t.Fatal(string(tail), err)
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
