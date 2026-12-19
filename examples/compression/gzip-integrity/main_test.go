package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"testing"
)

func sample(t *testing.T) []byte {
	t.Helper()
	b, err := member()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTrailer(t *testing.T) {
	b := sample(t)
	tail := b[len(b)-8:]
	if binary.LittleEndian.Uint32(tail[:4]) != crc32.ChecksumIEEE([]byte(payload)) || binary.LittleEndian.Uint32(tail[4:]) != uint32(len(payload)) {
		t.Fatal(tail)
	}
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if string(got) != payload || err != nil {
		t.Fatal(string(got), err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestChecksumAndSize(t *testing.T) {
	for _, offset := range []int{8, 4} {
		b := sample(t)
		b[len(b)-offset] ^= 1
		r, err := gzip.NewReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if string(got) != payload || !errors.Is(err, gzip.ErrChecksum) {
			t.Fatal(string(got), err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTruncatedAndInvalid(t *testing.T) {
	b := sample(t)
	invalid := bytes.Clone(b)
	invalid[0] ^= 1
	if _, err := gzip.NewReader(bytes.NewReader(invalid)); !errors.Is(err, gzip.ErrHeader) {
		t.Fatal(err)
	}
	for _, end := range []int{1, 10, len(b) - 9, len(b) - 1} {
		r, err := gzip.NewReader(bytes.NewReader(b[:end]))
		if err == nil {
			_, err = io.ReadAll(r)
			_ = r.Close()
		}
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(end, err)
		}
	}
}

func TestEarlyClose(t *testing.T) {
	b := sample(t)
	b[len(b)-8] ^= 1
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestJSONBeforeIntegrity(t *testing.T) {
	b := sample(t)
	b[len(b)-8] ^= 1
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var value record
	if err := json.NewDecoder(r).Decode(&value); err != nil || value.Count != 7 {
		t.Fatal(value, err)
	}
	got, err := io.ReadAll(r)
	if len(got) != 0 || !errors.Is(err, gzip.ErrChecksum) {
		t.Fatal(got, err)
	}
	if err := r.Close(); err != nil {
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
