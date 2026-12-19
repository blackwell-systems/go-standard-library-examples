package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

type trackedReader struct {
	*strings.Reader
	closed bool
}

func (r *trackedReader) Close() error {
	r.closed = true
	return nil
}

func TestNopCloser(t *testing.T) {
	src := &trackedReader{Reader: strings.NewReader("ABCD")}
	r := io.NopCloser(src)
	if err := r.Close(); err != nil || src.closed {
		t.Fatalf("close: %v underlying=%v", err, src.closed)
	}
	w, ok := r.(io.WriterTo)
	if !ok {
		t.Fatal("WriterTo not forwarded")
	}
	var dst bytes.Buffer
	n, err := w.WriteTo(&dst)
	if n != 4 || err != nil || dst.String() != "ABCD" {
		t.Fatalf("got %d %v %q", n, err, &dst)
	}
	if err := src.Close(); err != nil || !src.closed {
		t.Fatalf("underlying close: %v %v", err, src.closed)
	}
}

func TestNopCloserReaderOnly(t *testing.T) {
	src := struct{ io.Reader }{strings.NewReader("AB")}
	r := io.NopCloser(src)
	if _, ok := r.(io.WriterTo); ok {
		t.Fatal("unexpected WriterTo")
	}
	data, err := io.ReadAll(r)
	if string(data) != "AB" || err != nil {
		t.Fatalf("got %q %v", data, err)
	}
}
