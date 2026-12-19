package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"hash/adler32"
	"io"
	"math/rand"
	"os"
	"testing"
)

func TestDictionaryAndFraming(t *testing.T) {
	dict, wrong, input := inputs()
	var b bytes.Buffer
	if err := pack(&b, input, dict); err != nil {
		t.Fatal(err)
	}
	encoded := b.Bytes()
	if len(encoded) < 10 || encoded[0]&15 != 8 || encoded[1]&32 == 0 || binary.BigEndian.Uint16(encoded[:2])%31 != 0 {
		t.Fatal("invalid header")
	}
	if binary.BigEndian.Uint32(encoded[2:6]) != adler32.Checksum(dict) || binary.BigEndian.Uint32(encoded[len(encoded)-4:]) != adler32.Checksum(input) {
		t.Fatal("checksum mismatch")
	}
	got, err := unpack(bytes.NewReader(encoded), dict)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatal(got, err)
	}
	for _, d := range [][]byte{nil, wrong} {
		if _, err := unpack(bytes.NewReader(encoded), d); !errors.Is(err, zlib.ErrDictionary) {
			t.Fatal(err)
		}
	}
	if _, err := zlib.NewReader(bytes.NewReader(encoded)); !errors.Is(err, zlib.ErrDictionary) {
		t.Fatal(err)
	}
}

func TestUnreferencedDictionary(t *testing.T) {
	dict, _, input := inputs()
	var b bytes.Buffer
	w := zlib.NewWriter(&b)
	if _, err := w.Write(input); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if b.Bytes()[1]&32 != 0 {
		t.Fatal("unexpected dictionary flag")
	}
	got, err := unpack(&b, dict)
	if err != nil || !bytes.Equal(got, input) {
		t.Fatal(got, err)
	}
}

func TestDictionaryResetAndStoredBlockRegression(t *testing.T) {
	dict, wrong, repeated := inputs()
	noise := make([]byte, 997)
	rand.New(rand.NewSource(73)).Read(noise)
	for level := zlib.HuffmanOnly; level <= zlib.BestCompression; level++ {
		var b bytes.Buffer
		w, err := zlib.NewWriterLevelDict(&b, level, dict)
		if err != nil {
			t.Fatal(level, err)
		}
		// Initialize with a complete member before reusing the reader.
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		r, err := zlib.NewReaderDict(bytes.NewReader(b.Bytes()), dict)
		if err != nil {
			t.Fatal(err)
		}
		reset := r.(zlib.Resetter)
		if got, err := io.ReadAll(r); err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
		for _, input := range [][]byte{noise, repeated, noise, nil} {
			b.Reset()
			w.Reset(&b)
			if _, err := w.Write(input); err != nil {
				t.Fatal(level, err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(level, err)
			}
			if err := reset.Reset(bytes.NewReader(b.Bytes()), dict); err != nil {
				t.Fatal(level, err)
			}
			got, err := io.ReadAll(r)
			if err != nil || !bytes.Equal(got, input) {
				t.Fatal(level, len(input), len(got), err)
			}
		}
		if err := reset.Reset(bytes.NewReader(b.Bytes()), wrong); !errors.Is(err, zlib.ErrDictionary) {
			t.Fatal(err)
		}
		// The failed Reset is not a usable stream. Reinitialize before reading.
		if err := reset.Reset(bytes.NewReader(b.Bytes()), dict); err != nil {
			t.Fatal(err)
		}
		if got, err := io.ReadAll(r); err != nil || len(got) != 0 {
			t.Fatal(got, err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInvalidLevels(t *testing.T) {
	for _, level := range []int{-3, 10} {
		var b bytes.Buffer
		w, err := zlib.NewWriterLevel(&b, level)
		if w != nil || err == nil || b.Len() != 0 {
			t.Fatal(level, w, err)
		}
		w, err = zlib.NewWriterLevelDict(&b, level, []byte("cedar"))
		if w != nil || err == nil || b.Len() != 0 {
			t.Fatal(level, w, err)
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
