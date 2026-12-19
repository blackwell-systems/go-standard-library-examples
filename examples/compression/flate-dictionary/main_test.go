package main

import (
	"bytes"
	"compress/flate"
	"io"
	"math/rand"
	"os"
	"testing"
)

func inputs() (dict, wrong, input []byte) {
	return []byte("cedar:count="), []byte("maple:count="),
		[]byte("cedar:count=7\ncedar:count=8\n")
}

func TestDictionaryAgreement(t *testing.T) {
	dict, wrong, input := inputs()
	var b bytes.Buffer
	if err := pack(&b, flate.BestCompression, input, dict); err != nil {
		t.Fatal(err)
	}
	good, err := unpack(bytes.NewReader(b.Bytes()), dict)
	if err != nil || !bytes.Equal(good, input) {
		t.Fatal(string(good), err)
	}
	// Pinned counterexample, not a guarantee for every wrong dictionary.
	bad, err := unpack(bytes.NewReader(b.Bytes()), wrong)
	if err != nil || bytes.Equal(bad, input) {
		t.Fatal(string(bad), err)
	}
}

func TestShortInputNeedsHighLevel(t *testing.T) {
	// In Go 1.27.4, levels 1 through 6 look for no matches in fewer than
	// 128 pending bytes; levels 7 through 9 do.
	data := make([]byte, 128)
	rand.New(rand.NewSource(1)).Read(data)
	for level := 1; level <= 9; level++ {
		for _, n := range []int{127, 128} {
			var plain, b bytes.Buffer
			if err := pack(&plain, level, data[:n], nil); err != nil {
				t.Fatal(err)
			}
			if err := pack(&b, level, data[:n], data); err != nil {
				t.Fatal(err)
			}
			if helped, want := b.Len() < plain.Len(), level >= 7 || n == 128; helped != want {
				t.Fatal(level, n, plain.Len(), b.Len())
			}
		}
	}
}

func TestDictionaryResetAndStoredBlockRegression(t *testing.T) {
	dict, _, repeated := inputs()
	noise := make([]byte, 997)
	rand.New(rand.NewSource(73)).Read(noise)
	for level := flate.HuffmanOnly; level <= flate.BestCompression; level++ {
		var b bytes.Buffer
		w, err := flate.NewWriterDict(&b, level, dict)
		if err != nil {
			t.Fatal(level, err)
		}
		r := flate.NewReaderDict(bytes.NewReader(nil), dict)
		reset := r.(flate.Resetter)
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
		if err := r.Close(); err != nil {
			t.Fatal(level, err)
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
