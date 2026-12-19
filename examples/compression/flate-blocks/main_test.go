package main

import (
	"bytes"
	"compress/flate"
	"errors"
	"io"
	"os"
	"testing"
)

// Independently constructed final stored block: LEN=5, NLEN=0xfffa.
var stored = []byte{1, 5, 0, 0xfa, 0xff, 'c', 'e', 'd', 'a', 'r'}

func TestIndependentStoredBlock(t *testing.T) {
	var out bytes.Buffer
	if err := decode(&out, bytes.NewReader(stored)); err != nil || out.String() != "cedar" {
		t.Fatal(out.String(), err)
	}
	// No surrounding checksum: a literal substitution can still decode.
	changed := bytes.Clone(stored)
	changed[5] = 'C'
	out.Reset()
	if err := decode(&out, bytes.NewReader(changed)); err != nil || out.String() != "Cedar" {
		t.Fatal(out.String(), err)
	}
}

func TestCorruptBlockAndTruncation(t *testing.T) {
	// BTYPE=3 is reserved, independently of encoder output.
	var corrupt flate.CorruptInputError
	if err := decode(io.Discard, bytes.NewReader([]byte{7})); !errors.As(err, &corrupt) {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := decode(&out, bytes.NewReader(stored[:len(stored)-1])); !errors.Is(err, io.ErrUnexpectedEOF) || out.String() != "ceda" {
		t.Fatal(out.String(), err)
	}
}

func TestFlushAndFinish(t *testing.T) {
	var b, out bytes.Buffer
	w, err := flate.NewWriter(&b, flate.DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil || b.Len() < 4 {
		t.Fatal(b.Len(), err)
	}
	if _, err := io.WriteString(w, "cedar"); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := decode(&out, bytes.NewReader(b.Bytes())); !errors.Is(err, io.ErrUnexpectedEOF) || out.String() != "cedar" {
		t.Fatal(out.String(), err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := decode(&out, &b); err != nil || out.String() != "cedar" {
		t.Fatal(out.String(), err)
	}
}

func TestLevelsAndSuffix(t *testing.T) {
	for level := flate.HuffmanOnly; level <= flate.BestCompression; level++ {
		var b, out bytes.Buffer
		if err := encode(&b, bytes.NewBufferString("cedar cedar"), level); err != nil {
			t.Fatal(level, err)
		}
		b.WriteString("TAIL")
		// bytes.Reader satisfies flate.Reader (io.Reader + io.ByteReader).
		src := bytes.NewReader(b.Bytes())
		var _ flate.Reader = src
		if err := decode(&out, src); err != nil || out.String() != "cedar cedar" {
			t.Fatal(level, out.String(), err)
		}
		tail, err := io.ReadAll(src)
		if err != nil || string(tail) != "TAIL" {
			t.Fatal(level, string(tail), err)
		}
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
