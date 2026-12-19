package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

type destination struct {
	bytes.Buffer
	closed bool
}

func (d *destination) Close() error {
	d.closed = true
	return nil
}

func TestLayeredCompletion(t *testing.T) {
	var d destination
	b := bufio.NewWriter(&d)
	enc := base64.NewEncoder(base64.StdEncoding, b)
	if _, err := io.WriteString(enc, "f"); err != nil {
		t.Fatal(err)
	}
	if b.Buffered() != 0 {
		t.Fatal("unexpected complete quantum")
	}
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	if b.Buffered() != 4 || d.Len() != 0 {
		t.Fatal(b.Buffered(), d.String())
	}
	if err := b.Flush(); err != nil || d.String() != "Zg==" || d.closed {
		t.Fatal(err, d.String(), d.closed)
	}
	if err := d.Close(); err != nil || !d.closed {
		t.Fatal(err)
	}
}

func TestChunkBoundaries(t *testing.T) {
	var d destination
	if err := encodeChunks(&d, "f", "oo", "b"); err != nil {
		t.Fatal(err)
	}
	if d.String() != "Zm9vYg==" || d.closed {
		t.Fatal(d.String(), d.closed)
	}
	r := iotest.OneByteReader(strings.NewReader("Zm9v\r\nYg=="))
	got, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, r))
	if err != nil || string(got) != "foob" {
		t.Fatal(got, err)
	}
	if base64.StdEncoding.EncodeToString([]byte("f"))+
		base64.StdEncoding.EncodeToString([]byte("oob")) == d.String() {
		t.Fatal("independent chunks unexpectedly equivalent")
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestWriteCloseAndFlushErrors(t *testing.T) {
	sentinel := errors.New("destination failure")
	w := failingWriter{sentinel}
	enc := base64.NewEncoder(base64.StdEncoding, w)
	if _, err := io.WriteString(enc, "foo"); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	enc = base64.NewEncoder(base64.StdEncoding, w)
	if _, err := io.WriteString(enc, "f"); err != nil {
		t.Fatal(err)
	}
	if err := enc.Close(); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if err := encodeChunks(w, "f"); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}

func TestTruncatedAndDataWithEOF(t *testing.T) {
	r := iotest.OneByteReader(strings.NewReader("Zm9vY"))
	got, err := io.ReadAll(base64.NewDecoder(base64.StdEncoding, r))
	if !errors.Is(err, io.ErrUnexpectedEOF) || string(got) != "foo" {
		t.Fatal(got, err)
	}
	r = iotest.DataErrReader(strings.NewReader("Zm9v"))
	got, err = io.ReadAll(base64.NewDecoder(base64.StdEncoding, r))
	if err != nil || string(got) != "foo" {
		t.Fatal(got, err)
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
