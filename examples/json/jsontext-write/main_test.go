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

func TestStateAndReset(t *testing.T) {
	var b strings.Builder
	e := jsontext.NewEncoder(&b)
	before := e.OutputOffset()
	if err := e.WriteToken(jsontext.EndArray); err == nil ||
		e.OutputOffset() != before {
		t.Fatal(e.OutputOffset(), err)
	}
	if err := e.WriteValue(jsontext.Value(`{ "n" : 7 }`)); err != nil {
		t.Fatal(err)
	}
	if b.String() != "{\"n\":7}\n" {
		t.Fatal(b.String())
	}
	b.Reset()
	e.Reset(&b)
	buf := append(e.AvailableBuffer(), "42"...)
	if err := e.WriteValue(buf); err != nil || b.String() != "42\n" {
		t.Fatal(b.String(), err)
	}
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteError(t *testing.T) {
	if err := writeArray(badWriter{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestEncoderStack(t *testing.T) {
	var b strings.Builder
	e := jsontext.NewEncoder(&b)
	for _, tok := range []jsontext.Token{
		jsontext.BeginObject, jsontext.String("a/b"),
		jsontext.BeginArray, jsontext.Int(1),
	} {
		if err := e.WriteToken(tok); err != nil {
			t.Fatal(err)
		}
	}
	kind, length := e.StackIndex(2)
	if e.StackDepth() != 2 || kind != jsontext.KindBeginArray ||
		length != 1 || e.StackPointer() != "/a~1b/0" {
		t.Fatal(kind, length, e.StackDepth(), e.StackPointer())
	}
	for _, tok := range []jsontext.Token{jsontext.EndArray, jsontext.EndObject} {
		if err := e.WriteToken(tok); err != nil {
			t.Fatal(err)
		}
	}
	if e.StackDepth() != 0 || b.String() != "{\"a/b\":[1]}\n" {
		t.Fatal(e.StackDepth(), b.String())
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
