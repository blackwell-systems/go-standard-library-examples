package main

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDocumentAndSequence(t *testing.T) {
	if got, err := readDocument(strings.NewReader("1 \n")); err != nil || got != 1 {
		t.Fatal(got, err)
	}
	if _, err := readDocument(strings.NewReader("1 2")); err == nil {
		t.Fatal("accepted trailing value")
	}
	if got, err := readSequence(strings.NewReader("1 2")); err != nil ||
		!reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatal(got, err)
	}
	if got, err := readSequence(strings.NewReader("1 [")); got != nil || err == nil {
		t.Fatal(got, err)
	}
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteFailure(t *testing.T) {
	if err := jsonv2.MarshalWrite(badWriter{}, 1); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestCallOptions(t *testing.T) {
	var out strings.Builder
	enc := jsontext.NewEncoder(&out)
	if err := jsonv2.MarshalEncode(enc, 1, jsonv2.StringifyNumbers(true)); err != nil {
		t.Fatal(err)
	}
	if err := jsonv2.MarshalEncode(enc, 2); err != nil {
		t.Fatal(err)
	}
	if out.String() != "\"1\"\n2\n" {
		t.Fatal(out.String())
	}
}

func TestSameValueAcrossBoundaries(t *testing.T) {
	type record struct {
		Name string `json:"name"`
		N    int    `json:"n"`
	}
	want := record{Name: "go", N: 7}
	data, err := jsonv2.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var stream bytes.Buffer
	if err := jsonv2.MarshalWrite(&stream, want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stream.Bytes(), data) {
		t.Fatal(stream.String(), string(data))
	}
	var got record
	if err := jsonv2.UnmarshalRead(&stream, &got); err != nil || got != want {
		t.Fatal(got, err)
	}
}

type badReader struct{}

func (badReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestReadFailure(t *testing.T) {
	if _, err := readDocument(badReader{}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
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
