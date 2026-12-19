package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand"
	"os"
	"testing"
)

func roundTrip(input []byte, level int) ([]byte, error) {
	encoded, err := pack(input, level)
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(encoded))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func TestAllLevels(t *testing.T) {
	noise := make([]byte, 257)
	rand.New(rand.NewSource(19)).Read(noise)
	for level := gzip.HuffmanOnly; level <= gzip.BestCompression; level++ {
		for _, input := range [][]byte{nil, []byte("x"), bytes.Repeat([]byte("ab"), 100), noise} {
			got, err := roundTrip(input, level)
			if err != nil || !bytes.Equal(got, input) {
				t.Fatal(level, len(input), err)
			}
		}
	}
}

func TestInvalidLevels(t *testing.T) {
	for _, level := range []int{-3, 10} {
		var dst bytes.Buffer
		w, err := gzip.NewWriterLevel(&dst, level)
		if w != nil || err == nil || dst.Len() != 0 {
			t.Fatal(level, w, err, dst.Len())
		}
	}
}

func TestNoCompressionStillFramed(t *testing.T) {
	var dst bytes.Buffer
	w, err := gzip.NewWriterLevel(&dst, gzip.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if dst.Len() <= 1 {
		t.Fatal("expected framing overhead for one byte")
	}
	r, err := gzip.NewReader(&dst)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "x" {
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
