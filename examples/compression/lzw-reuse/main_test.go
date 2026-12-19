package main

import (
	"bufio"
	"bytes"
	"compress/lzw"
	"errors"
	"io"
	"os"
	"testing"
)

func TestConcreteAndReset(t *testing.T) {
	w := lzw.NewWriter(io.Discard, lzw.LSB, 8).(*lzw.Writer)
	r := lzw.NewReader(bytes.NewReader(nil), lzw.LSB, 8).(*lzw.Reader)
	for _, tc := range []struct {
		input []byte
		order lzw.Order
		width int
	}{{[]byte("cedar"), lzw.LSB, 8}, {[]byte{0, 1, 3, 2}, lzw.MSB, 2}, {nil, lzw.LSB, 3}} {
		got, err := transfer(w, r, tc.input, tc.order, tc.width)
		if err != nil || !bytes.Equal(got, tc.input) {
			t.Fatal(got, err)
		}
		if n, err := w.Write([]byte{0}); n != 0 || err == nil {
			t.Fatal(n, err)
		}
		if n, err := r.Read(make([]byte, 1)); n != 0 || err == nil {
			t.Fatal(n, err)
		}
	}
}

func TestInvalidReset(t *testing.T) {
	var w lzw.Writer
	var r lzw.Reader
	w.Reset(io.Discard, lzw.Order(7), 8)
	if _, err := w.Write([]byte{0}); err == nil {
		t.Fatal("invalid order accepted")
	}
	r.Reset(bytes.NewReader(nil), lzw.LSB, 1)
	if _, err := r.Read(make([]byte, 1)); err == nil {
		t.Fatal("invalid width accepted")
	}
	got, err := transfer(&w, &r, []byte("cedar"), lzw.MSB, 8)
	if err != nil || string(got) != "cedar" {
		t.Fatal(got, err)
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestFailedCloseThenReset(t *testing.T) {
	w := lzw.NewWriter(failingSink{}, lzw.LSB, 8).(*lzw.Writer)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
	// Pinned observation: repeating Close can hide the first failure.
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var r lzw.Reader
	got, err := transfer(w, &r, []byte("maple"), lzw.LSB, 8)
	if err != nil || string(got) != "maple" {
		t.Fatal(got, err)
	}
}

func TestCloseFlushesBufferedDestination(t *testing.T) {
	var b bytes.Buffer
	w := lzw.NewWriter(bufio.NewWriter(&b), lzw.LSB, 8)
	if _, err := w.Write([]byte("cedar")); err != nil || b.Len() != 0 {
		t.Fatal(err, b.Len())
	}
	if err := w.Close(); err != nil || b.Len() == 0 {
		t.Fatal(err, b.Len())
	}
}

type ownedBuffer struct {
	bytes.Buffer
	closed bool
}

func (b *ownedBuffer) Close() error { b.closed = true; return nil }

func TestOwnershipAndSuffix(t *testing.T) {
	var b ownedBuffer
	w := lzw.NewWriter(&b, lzw.LSB, 8)
	if _, err := w.Write([]byte("cedar")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil || b.closed {
		t.Fatal(err, b.closed)
	}
	b.WriteString("TAIL")
	r := lzw.NewReader(&b, lzw.LSB, 8)
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "cedar" {
		t.Fatal(got, err)
	}
	if err := r.Close(); err != nil || b.closed || b.String() != "TAIL" {
		t.Fatal(err, b.closed, b.String())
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
