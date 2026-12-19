package main

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"os"
	"testing"
)

func TestJoinAndFallback(t *testing.T) {
	skip := jsonv2.MarshalToFunc(func(*jsontext.Encoder, Code) error {
		return errors.ErrUnsupported
	})
	joined := jsonv2.JoinMarshalers(skip, codeMarshal())
	got, err := jsonv2.Marshal(Code(7), jsonv2.WithMarshalers(joined))
	if err != nil || string(got) != `"7"` {
		t.Fatal(string(got), err)
	}
	skipBytes := jsonv2.MarshalFunc(func(Code) ([]byte, error) {
		return nil, errors.ErrUnsupported
	})
	if _, err := jsonv2.Marshal(Code(7), jsonv2.WithMarshalers(skipBytes)); err == nil {
		t.Fatal("byte form accepted unsupported fallback")
	}
	skipRead := jsonv2.UnmarshalFromFunc(func(*jsontext.Decoder, *Code) error {
		return errors.ErrUnsupported
	})
	var v Code
	if err := jsonv2.Unmarshal([]byte(`"7"`), &v,
		jsonv2.WithUnmarshalers(jsonv2.JoinUnmarshalers(skipRead, codeUnmarshal()))); err != nil || v != 7 {
		t.Fatal(v, err)
	}
}

func TestOptionPrecedence(t *testing.T) {
	opts := jsonv2.JoinOptions(jsonv2.StringifyNumbers(true),
		jsonv2.StringifyNumbers(false))
	got, ok := jsonv2.GetOption(opts, jsonv2.StringifyNumbers)
	if !ok || got {
		t.Fatal(got, ok)
	}
}

func TestByteUnmarshalFallbackRejected(t *testing.T) {
	skip := jsonv2.UnmarshalFunc(func([]byte, *Code) error {
		return errors.ErrUnsupported
	})
	var v Code
	if err := jsonv2.Unmarshal([]byte("7"), &v,
		jsonv2.WithUnmarshalers(skip)); err == nil {
		t.Fatal("byte form accepted unsupported fallback")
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
