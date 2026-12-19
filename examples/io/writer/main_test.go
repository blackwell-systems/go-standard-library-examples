package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type partialWriter struct {
	n   int
	err error
}

func (w partialWriter) Write(p []byte) (int, error) {
	return w.n, w.err
}

func TestWriterDestinations(t *testing.T) {
	p := []byte("ready")
	var buf bytes.Buffer
	var dst io.Writer = &buf
	n, err := dst.Write(p)
	if n != len(p) || err != nil || buf.String() != "ready" {
		t.Fatalf("buffer: n=%d err=%v data=%q", n, err, buf.String())
	}
	dst = io.Discard
	n, err = dst.Write(p)
	if n != len(p) || err != nil || string(p) != "ready" {
		t.Fatalf("discard: n=%d err=%v data=%q", n, err, p)
	}
}

func TestPartialWrite(t *testing.T) {
	failure := errors.New("destination full")
	for _, tc := range []struct {
		w    partialWriter
		want error
	}{
		{partialWriter{2, failure}, failure},
		{partialWriter{0, failure}, failure},
		{partialWriter{5, failure}, failure},
	} {
		var dst io.Writer = tc.w
		n, err := dst.Write([]byte("ready"))
		if n != tc.w.n || err != tc.want {
			t.Errorf("got (%d, %v), want (%d, %v)", n, err, tc.w.n, tc.want)
		}
	}
}
