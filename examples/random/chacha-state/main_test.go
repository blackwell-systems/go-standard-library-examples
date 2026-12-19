package main

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"os"
	"testing"
)

func readExactly(t *testing.T, c *rand.ChaCha8, p []byte) {
	t.Helper()
	if n, err := c.Read(p); err != nil || n != len(p) {
		t.Fatal(n, err)
	}
}

func TestReadPartitionsAndSnapshots(t *testing.T) {
	seed := [32]byte{1}
	expected := make([]byte, 128)
	readExactly(t, rand.NewChaCha8(seed), expected)
	for k := 0; k <= len(expected); k++ {
		a := rand.NewChaCha8(seed)
		prefix := make([]byte, k)
		readExactly(t, a, prefix)
		if !bytes.Equal(prefix, expected[:k]) {
			t.Fatal(k, "prefix")
		}
		data, err := a.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		for _, capacity := range []int{2, 128} {
			p := make([]byte, 2, capacity)
			copy(p, "p:")
			got, err := a.AppendBinary(p)
			if err != nil || string(p) != "p:" || string(got[:2]) != "p:" || !bytes.Equal(got[2:], data) {
				t.Fatal(k, err)
			}
		}
		var restored rand.ChaCha8
		if err := restored.UnmarshalBinary(data); err != nil {
			t.Fatal(k, err)
		}
		suffix := make([]byte, len(expected)-k)
		readExactly(t, &restored, suffix)
		if !bytes.Equal(suffix, expected[k:]) {
			t.Fatal(k, "suffix")
		}
		// Seed clears pending read bytes as well as the core state.
		a.Seed(seed)
		all := make([]byte, len(expected))
		readExactly(t, a, all)
		if !bytes.Equal(all, expected) {
			t.Fatal(k, "seed")
		}
	}
}

func TestFreshInvalidState(t *testing.T) {
	for _, bad := range [][]byte{nil, []byte("wrong"), []byte("readbuf:")} {
		var c rand.ChaCha8
		if err := c.UnmarshalBinary(bad); err == nil {
			t.Fatal("expected error")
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
		t.Fatalf("got %q want %q", b.Bytes(), want)
	}
}

type failingWriter struct {
	calls, failAt int
	err           error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}

func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected failure")
	for k := 1; k <= 2; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
