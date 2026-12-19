package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func TestTransfer(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("abc"),
		bytes.Repeat([]byte("x"), 128*1024)} {
		got, err := transfer(data)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal(len(got), err)
		}
	}
}

func TestPipeDeadline(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := errors.Join(reader.Close(), writer.Close()); err != nil {
			t.Error(err)
		}
	}()
	if err := reader.SetReadDeadline(time.Now().Add(-time.Second)); err != nil {
		if errors.Is(err, os.ErrNoDeadline) {
			t.Skip("pipe deadline unsupported on this platform")
		}
		t.Fatal(err)
	}
	var b [1]byte
	n, err := reader.Read(b[:])
	if n != 0 || !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal(n, err)
	}
	if err := reader.SetReadDeadline(time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(reader, b[:]); err != nil || b[0] != 'x' {
		t.Fatal(b, err)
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
