package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/adler32"
	"io"
	"os"
	"testing"
)

func sample(t *testing.T) []byte {
	t.Helper()
	b, err := pack()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestChecksumAndClose(t *testing.T) {
	b := sample(t)
	if binary.BigEndian.Uint32(b[len(b)-4:]) != adler32.Checksum([]byte(payload)) {
		t.Fatal("checksum mismatch")
	}
	b[len(b)-1] ^= 1
	r, err := zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if string(got) != payload || !errors.Is(err, zlib.ErrChecksum) {
		t.Fatal(string(got), err)
	}
	// Go 1.27.4: Close retains the prior non-EOF read error.
	if err := r.Close(); !errors.Is(err, zlib.ErrChecksum) {
		t.Fatal(err)
	}
	r, err = zlib.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestBadHeaderAndTruncation(t *testing.T) {
	b := sample(t)
	bad := bytes.Clone(b)
	bad[0] ^= 1
	if _, err := zlib.NewReader(bytes.NewReader(bad)); !errors.Is(err, zlib.ErrHeader) {
		t.Fatal(err)
	}
	for _, end := range []int{1, 2, len(b) - 5, len(b) - 1} {
		r, err := zlib.NewReader(bytes.NewReader(b[:end]))
		if err == nil {
			_, err = io.ReadAll(r)
			_ = r.Close()
		}
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(end, err)
		}
	}
}

func TestLimitAndIntegrity(t *testing.T) {
	b := sample(t)
	for _, cap := range []int64{int64(len(payload)), int64(len(payload) + 1)} {
		got, err := verified(bytes.NewReader(b), cap)
		if err != nil || string(got) != payload {
			t.Fatal(cap, got, err)
		}
	}
	for _, cap := range []int64{-1, int64(len(payload) - 1), 1<<20 + 1} {
		got, err := verified(bytes.NewReader(b), cap)
		if got != nil || err == nil {
			t.Fatal(cap, got, err)
		}
	}
	b[len(b)-1] ^= 1
	got, err := verified(bytes.NewReader(b), int64(len(payload)))
	if got != nil || !errors.Is(err, zlib.ErrChecksum) {
		t.Fatal(got, err)
	}
}

func TestTrailingBytes(t *testing.T) {
	src := bytes.NewReader(append(sample(t), "TAIL"...))
	r, err := zlib.NewReader(src)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != payload {
		t.Fatal(got, err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	suffix, err := io.ReadAll(src)
	if err != nil || string(suffix) != "TAIL" {
		t.Fatal(suffix, err)
	}
}

func TestFlushAndClose(t *testing.T) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := w.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	r, err := zlib.NewReader(bytes.NewReader(b.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if string(got) != payload || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(got, err)
	}
	_ = r.Close()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err = verified(&b, 64)
	if err != nil || string(got) != payload {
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
