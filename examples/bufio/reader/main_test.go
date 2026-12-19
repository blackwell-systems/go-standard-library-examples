package main

import (
	"bufio"
	"errors"
	"io"
	"strings"
	"testing"
)

type dataErrorReader struct {
	data string
	err  error
}

func (r *dataErrorReader) Read(p []byte) (int, error) {
	if r.data == "" {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	if r.data == "" {
		return n, r.err
	}
	return n, nil
}

func TestPendingError(t *testing.T) {
	failure := errors.New("source failure")
	r := bufio.NewReaderSize(&dataErrorReader{"abc", failure}, 16)
	p := make([]byte, 2)
	for _, want := range []string{"ab", "c"} {
		n, err := r.Read(p)
		if string(p[:n]) != want || err != nil {
			t.Fatal(n, err)
		}
	}
	if n, err := r.Read(p); n != 0 || !errors.Is(err, failure) {
		t.Fatal(n, err)
	}
	if n, err := r.Read(p); n != 0 || err != io.EOF {
		t.Fatal(n, err)
	}
}

func TestReadAheadAndReset(t *testing.T) {
	src := strings.NewReader("header:payload")
	r := bufio.NewReaderSize(src, 16)
	p, err := r.Peek(7)
	if err != nil || string(p) != "header:" || src.Len() != 0 {
		t.Fatal(string(p), err, src.Len())
	}
	if r.Buffered() != 14 || r.Size() < 16 {
		t.Fatal(r.Buffered(), r.Size())
	}
	if n, err := r.Discard(7); n != 7 || err != nil {
		t.Fatal(n, err)
	}
	if r.Buffered() != 7 {
		t.Fatal(r.Buffered())
	}
	if bufio.NewReaderSize(r, 16) != r {
		t.Fatal("expected wrapper reuse")
	}
	r.Reset(r)
	if r.Buffered() != 7 {
		t.Fatal("self reset changed state")
	}
	r.Reset(strings.NewReader("new"))
	if r.Buffered() != 0 {
		t.Fatal("reset retained data")
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "new" {
		t.Fatal(string(got), err)
	}
}

func TestReadFull(t *testing.T) {
	r := bufio.NewReaderSize(&chunkReader{data: "abc"}, 16)
	p := make([]byte, 4)
	n, err := io.ReadFull(r, p)
	if n != 3 || err != io.ErrUnexpectedEOF || string(p[:n]) != "abc" {
		t.Fatal(n, err)
	}
}
