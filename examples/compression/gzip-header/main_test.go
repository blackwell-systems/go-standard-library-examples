package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestHeaderRoundTrip(t *testing.T) {
	var b bytes.Buffer
	mod := time.Unix(1700000000, 0)
	if err := encode(&b, "caf\u00e9.txt", mod); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte{'c', 'a', 'f', 0xe9, '.', 't', 'x', 't', 0}) {
		t.Fatal("missing Latin-1 name")
	}
	h, err := readHeader(&b)
	if err != nil || h.Name != "caf\u00e9.txt" || h.Comment != "station" || !bytes.Equal(h.Extra, []byte{1, 2}) || !h.ModTime.Equal(mod) || h.OS != 255 {
		t.Fatal(h, err)
	}
}

func TestInvalidHeader(t *testing.T) {
	for _, name := range []string{"a\x00b", "\u0100"} {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Name = name
		if err := w.Close(); err == nil {
			t.Fatal("accepted invalid name", name)
		}
	}
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Extra = make([]byte, 65536)
	if err := w.Flush(); err == nil {
		t.Fatal("accepted oversized extra")
	}
}

func TestLongNameCannotBeReadBack(t *testing.T) {
	for size, want := range map[int]error{511: nil, 512: gzip.ErrHeader} {
		var b bytes.Buffer
		if err := encode(&b, strings.Repeat("n", size), time.Time{}); err != nil {
			t.Fatal(err)
		}
		if _, err := readHeader(&b); err != want {
			t.Fatal(size, err)
		}
	}
}

func TestLateTimeWraps(t *testing.T) {
	var b bytes.Buffer
	if err := encode(&b, "n", time.Unix(1<<32+5, 0)); err != nil {
		t.Fatal(err)
	}
	h, err := readHeader(&b)
	if err != nil || h.ModTime.Unix() != 5 {
		t.Fatal(h.ModTime, err)
	}
}

func TestFirstOperationEmitsHeader(t *testing.T) {
	for _, first := range []string{"write", "flush"} {
		var b bytes.Buffer
		w := gzip.NewWriter(&b)
		w.Name = "initial"
		if b.Len() != 0 {
			t.Fatal("header emitted at construction")
		}
		var err error
		if first == "write" {
			_, err = io.WriteString(w, "x")
		} else {
			err = w.Flush()
		}
		if err != nil {
			t.Fatal(err)
		}
		// Pinned observation: subsequent field assignment cannot rewrite the header.
		w.Name = "later"
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		h, err := readHeader(&b)
		if err != nil || h.Name != "initial" {
			t.Fatal(first, h, err)
		}
	}
}

func TestResetClearsHeader(t *testing.T) {
	var a, b bytes.Buffer
	w := gzip.NewWriter(&a)
	w.Name, w.Comment, w.OS = "old", "old", 3
	w.Extra = []byte{1}
	w.ModTime = time.Unix(10, 0)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	w.Reset(&b)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	h, err := readHeader(&b)
	if err != nil || h.Name != "" || h.Comment != "" || len(h.Extra) != 0 || !h.ModTime.IsZero() || h.OS != 255 {
		t.Fatal(h, err)
	}
}

func TestEpochMeansUnset(t *testing.T) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.ModTime = time.Unix(0, 0)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	h, err := readHeader(&b)
	if err != nil || !h.ModTime.IsZero() {
		t.Fatal(h, err)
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
