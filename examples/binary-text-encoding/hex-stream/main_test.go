package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

func TestFragmentedInput(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []byte
		err  error
	}{
		{"00AbFF", []byte{0, 0xAB, 0xFF}, nil},
		{"12f", []byte{0x12}, io.ErrUnexpectedEOF},
		{"12x", []byte{0x12}, hex.InvalidByteError('x')},
	} {
		r := iotest.OneByteReader(strings.NewReader(tc.text))
		got, err := io.ReadAll(hex.NewDecoder(r))
		if !bytes.Equal(got, tc.want) || !errors.Is(err, tc.err) {
			t.Fatal(tc.text, got, err)
		}
	}
}

func TestEncoderAndDump(t *testing.T) {
	raw := []byte("0123456789abcdef!")
	var b bytes.Buffer
	if err := encodeChunks(&b, raw[:1], raw[1:]); err != nil ||
		b.String() != hex.EncodeToString(raw) {
		t.Fatal(b.String(), err)
	}
	b.Reset()
	d := hex.Dumper(&b)
	if _, err := d.Write(raw); err != nil {
		t.Fatal(err)
	}
	if b.String() == hex.Dump(raw) {
		t.Fatal("partial dump line already complete")
	}
	if err := d.Close(); err != nil || b.String() != hex.Dump(raw) {
		t.Fatal(b.String(), err)
	}
}

type failingWriter struct {
	bytes.Buffer
	err error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return w.Buffer.Write(p)
}

func TestFailureBoundaries(t *testing.T) {
	sentinel := errors.New("destination failure")
	w := &failingWriter{err: sentinel}
	if err := encodeChunks(w, []byte("a")); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	if err := dumpChunks(w, []byte("a")); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	w.err = nil
	d := hex.Dumper(w)
	if _, err := d.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	w.err = sentinel
	if err := d.Close(); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
}

func TestDumperAfterClose(t *testing.T) {
	sentinel := errors.New("destination failure")
	w := &failingWriter{}
	d := hex.Dumper(w)
	if _, err := d.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	w.err = sentinel
	if err := d.Close(); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	// Go 1.27.4 does not repeat the error.
	if err := d.Close(); err != nil {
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
