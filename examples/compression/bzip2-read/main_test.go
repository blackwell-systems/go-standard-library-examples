package main

import (
	"bytes"
	"compress/bzip2"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

const plain = "station=cedar\ncount=7\n"

func sample(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(sampleHex)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestExternalVector(t *testing.T) {
	b := sample(t)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != "a12602272cb057abf48006970f84479bdeb7c3243b39af8eadeaa0b5efcf6506" || fmt.Sprintf("%x", sha256.Sum256([]byte(plain))) != "37cf08f02614c142a5b9637cadd3db00fe7e7e230aeb2e4c376fe4a5ba9773fb" {
		t.Fatal("sample provenance mismatch")
	}
	var out bytes.Buffer
	if err := expand(bytes.NewReader(b), &out); err != nil || out.String() != plain {
		t.Fatal(out.String(), err)
	}
}

func TestConcatenation(t *testing.T) {
	b := sample(t)
	got, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(append(bytes.Clone(b), b...))))
	if err != nil || string(got) != plain+plain {
		t.Fatal(string(got), err)
	}
}

func TestHeaderAndTruncation(t *testing.T) {
	b := sample(t)
	bad := bytes.Clone(b)
	bad[0] ^= 1
	// NewReader has no error result: validation occurs during reads.
	r := bzip2.NewReader(bytes.NewReader(bad))
	var structural bzip2.StructuralError
	if _, err := io.ReadAll(r); !errors.As(err, &structural) {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(b[:len(b)-1]))); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

func TestBlockChecksum(t *testing.T) {
	b := sample(t)
	// Four-byte file header, six-byte block magic, then block CRC.
	b[10] ^= 1
	got, err := io.ReadAll(bzip2.NewReader(bytes.NewReader(b)))
	var structural bzip2.StructuralError
	if string(got) != plain || !errors.As(err, &structural) {
		t.Fatal(string(got), err)
	}
}

type ownedSource struct {
	*bytes.Reader
	closed bool
}

func (s *ownedSource) Close() error { s.closed = true; return nil }

type ownedSink struct {
	bytes.Buffer
	closed bool
}

func (s *ownedSink) Close() error { s.closed = true; return nil }

func TestZeros(t *testing.T) {
	b, err := hex.DecodeString(zerosHex)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := expand(bytes.NewReader(b), &out); err != nil || !bytes.Equal(out.Bytes(), make([]byte, 4<<20)) {
		t.Fatal(out.Len(), err)
	}
}

func TestOwnership(t *testing.T) {
	src := &ownedSource{Reader: bytes.NewReader(sample(t))}
	var dst ownedSink
	if err := expand(src, &dst); err != nil || src.closed || dst.closed || dst.String() != plain {
		t.Fatal(err, src.closed, dst.closed, dst.String())
	}
}

type readerOnly struct{ r *bytes.Reader }

func (r readerOnly) Read(p []byte) (int, error) { return r.r.Read(p) }

func TestReadAhead(t *testing.T) {
	b := sample(t)
	joined := append(bytes.Clone(b), b...)
	direct := bytes.NewReader(joined)
	wrapped := bytes.NewReader(joined)
	for _, src := range []io.Reader{direct, readerOnly{wrapped}} {
		var first [1]byte
		if _, err := io.ReadFull(bzip2.NewReader(src), first[:]); err != nil || first[0] != plain[0] {
			t.Fatal(first, err)
		}
	}
	// Pinned observation: the reader-only adapter permits extra read-ahead.
	if direct.Len() <= wrapped.Len() {
		t.Fatal(direct.Len(), wrapped.Len())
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
