package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"
)

func TestReadChunks(t *testing.T) {
	const want = "\"Go l\"\n\"ibra\"\n\"ry\"\n"
	for _, together := range []bool{false, true} {
		r := strings.NewReader("Go library")
		var out bytes.Buffer
		var err error
		if together {
			err = readChunks(iotest.DataErrReader(r), &out)
		} else {
			err = readChunks(r, &out)
		}
		if err != nil || out.String() != want {
			t.Fatalf("together=%v: got %q, err=%v", together, out.String(), err)
		}
	}
}

func TestReadChunksError(t *testing.T) {
	want := errors.New("read failure")
	var out bytes.Buffer
	if err := readChunks(iotest.ErrReader(want), &out); !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

type finalErrorReader struct {
	done bool
	err  error
}

func (r *finalErrorReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, r.err
	}
	r.done = true
	return copy(p, "AB"), r.err
}

func TestPartialReadError(t *testing.T) {
	failure := errors.New("read failure")
	var out bytes.Buffer
	err := readChunks(&finalErrorReader{err: failure}, &out)
	if err != failure || out.String() != "\"AB\"\n" {
		t.Fatalf("got %q, %v", out.String(), err)
	}
}

func TestOutputError(t *testing.T) {
	failure := errors.New("write failure")
	err := readChunks(strings.NewReader("AB"), errorWriter{failure})
	if err != failure {
		t.Fatalf("got %v, want %v", err, failure)
	}
}

type errorWriter struct{ err error }

func (w errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestShortReadChunks(t *testing.T) {
	r := iotest.HalfReader(strings.NewReader("Go library"))
	var out bytes.Buffer
	if err := readChunks(r, &out); err != nil {
		t.Fatal(err)
	}
	const want = "\"Go\"\n\" l\"\n\"ib\"\n\"ra\"\n\"ry\"\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}
