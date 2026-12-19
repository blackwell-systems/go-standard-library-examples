package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestReadAheadAndArray(t *testing.T) {
	src := strings.NewReader("1 2")
	d := json.NewDecoder(src)
	var first int
	if err := d.Decode(&first); err != nil || first != 1 || d.InputOffset() != 1 {
		t.Fatal(first, d.InputOffset(), err)
	}
	tail, err := io.ReadAll(io.MultiReader(d.Buffered(), src))
	if err != nil || string(tail) != " 2" {
		t.Fatal(string(tail), err)
	}
	d = json.NewDecoder(strings.NewReader("[1,2]"))
	open, err := d.Token()
	if err != nil || open != json.Delim('[') {
		t.Fatal(open, err)
	}
	var values []int
	for d.More() {
		var v int
		if err := d.Decode(&v); err != nil {
			t.Fatal(err)
		}
		values = append(values, v)
	}
	closeToken, err := d.Token()
	if err != nil || closeToken != json.Delim(']') ||
		!reflect.DeepEqual(values, []int{1, 2}) {
		t.Fatal(closeToken, values, err)
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestStreamErrors(t *testing.T) {
	if err := writeValues(badWriter{}, 1); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	if got, err := readValues(strings.NewReader("1 [")); got != nil || err == nil {
		t.Fatal(got, err)
	}
}

func TestSameValueAcrossBoundaries(t *testing.T) {
	type record struct {
		Name string `json:"name"`
		N    int    `json:"n"`
	}
	want := record{Name: "go", N: 7}
	data, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var stream bytes.Buffer
	enc := json.NewEncoder(&stream)
	if err := enc.Encode(want); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stream.Bytes(), append(data, '\n')) {
		t.Fatal(stream.String(), string(data))
	}
	dec := json.NewDecoder(&stream)
	var got record
	if err := dec.Decode(&got); err != nil || got != want {
		t.Fatal(got, err)
	}
	if err := dec.Decode(&got); !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func TestUnknownFields(t *testing.T) {
	d := json.NewDecoder(strings.NewReader(`{"N":7,"extra":1}`))
	d.DisallowUnknownFields()
	var v struct {
		N int
	}
	if err := d.Decode(&v); err == nil {
		t.Fatal("accepted unknown field")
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
