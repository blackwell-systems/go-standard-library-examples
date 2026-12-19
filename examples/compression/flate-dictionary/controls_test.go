package main

import (
	"bytes"
	"compress/flate"
	"io"
	"math/rand"
	"testing"
)

func TestFreshDictionaryWriter(t *testing.T) {
	dict := bytes.Repeat([]byte("cedar:count="), 30)
	noise := make([]byte, 997)
	rand.New(rand.NewSource(73)).Read(noise)
	for level := flate.HuffmanOnly; level <= flate.BestCompression; level++ {
		var b bytes.Buffer
		w, err := flate.NewWriterDict(&b, level, dict)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(noise); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		r := flate.NewReaderDict(&b, dict)
		got, err := io.ReadAll(r)
		if err != nil || !bytes.Equal(got, noise) {
			t.Fatal(level, len(got), err)
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
