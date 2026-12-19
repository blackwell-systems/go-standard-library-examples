package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestMultiReader(t *testing.T) {
	r := io.MultiReader(iotest.DataErrReader(strings.NewReader("AB")),
		strings.NewReader(""), strings.NewReader("CD"))
	p := make([]byte, 4)
	n, err := r.Read(p)
	if n != 2 || err != nil || string(p[:n]) != "AB" {
		t.Fatalf("first read: %d %q %v", n, p[:n], err)
	}
	data, err := io.ReadAll(r)
	if string(data) != "CD" || err != nil {
		t.Fatalf("remaining: %q %v", data, err)
	}
	if n, err := io.MultiReader().Read(p); n != 0 || err != io.EOF {
		t.Fatalf("empty: %d %v", n, err)
	}
}

func TestMultiReaderError(t *testing.T) {
	failure := errors.New("read failure")
	later := strings.NewReader("CD")
	r := io.MultiReader(strings.NewReader("AB"),
		iotest.ErrReader(failure), later)
	data, err := io.ReadAll(r)
	if string(data) != "AB" || err != failure || later.Len() != 2 {
		t.Fatalf("got %q %v, remaining=%d", data, err, later.Len())
	}
}

func TestMultiWriterFailure(t *testing.T) {
	failure := errors.New("write failure")
	for _, injected := range []error{failure, nil} {
		var first, last bytes.Buffer
		middle := &partialWriter{err: injected}
		n, err := io.MultiWriter(&first, middle, &last).Write([]byte("ABCD"))
		want := injected
		if want == nil {
			want = io.ErrShortWrite
		}
		if n != 1 || err != want || first.String() != "ABCD" ||
			middle.String() != "A" || last.Len() != 0 {
			t.Fatalf("got %d %v %q %q %q", n, err, &first, middle, &last)
		}
	}
	if n, err := io.MultiWriter().Write([]byte("AB")); n != 2 || err != nil {
		t.Fatalf("empty: %d %v", n, err)
	}
}

func TestTeeReader(t *testing.T) {
	src := strings.NewReader("ABCD")
	var seen bytes.Buffer
	r := io.TeeReader(src, &seen)
	p := make([]byte, 2)
	n, err := r.Read(p)
	if n != 2 || err != nil || seen.String() != "AB" || src.Len() != 2 {
		t.Fatalf("got %d %v %q remaining=%d", n, err, &seen, src.Len())
	}
	data, err := io.ReadAll(r)
	if string(data) != "CD" || err != nil || seen.String() != "ABCD" {
		t.Fatalf("got %q %v %q", data, err, &seen)
	}
}

func TestTeeReaderWriteFailure(t *testing.T) {
	failure := errors.New("write failure")
	src := strings.NewReader("ABCD")
	seen := &partialWriter{err: failure}
	p := make([]byte, 2)
	n, err := io.TeeReader(src, seen).Read(p)
	if n != 1 || err != failure || string(p[:n]) != "A" ||
		seen.String() != "A" || src.Len() != 2 {
		t.Fatalf("got %d %v %q remaining=%d", n, err, seen, src.Len())
	}
}
