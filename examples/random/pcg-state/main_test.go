package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"math/rand/v2"
	"os"
	"testing"
)

func TestPCGSnapshotOracle(t *testing.T) {
	p := rand.NewPCG(7, 11)
	if p.Uint64() != 0x3b4b1755e7608772 {
		t.Fatal("first word")
	}
	data, err := p.MarshalBinary()
	if err != nil || hex.EncodeToString(data) != "7063673ab6253f2608b6411efac614d1d5361646" {
		t.Fatal(err, hex.EncodeToString(data))
	}
	for _, capacity := range []int{2, 128} {
		prefix := make([]byte, 2, capacity)
		copy(prefix, "p:")
		got, err := p.AppendBinary(prefix)
		if err != nil || string(prefix) != "p:" || string(got[:2]) != "p:" || !bytes.Equal(got[2:], data) {
			t.Fatal(err, got)
		}
	}
	var q rand.PCG
	if err := q.UnmarshalBinary(data); err != nil {
		t.Fatal(err)
	}
	for _, want := range []uint64{0x649ad460dc67484b, 0x8536395c5ff495d2} {
		if p.Uint64() != want || q.Uint64() != want {
			t.Fatal(want)
		}
	}
}

func TestPCGInvalidRestore(t *testing.T) {
	p := rand.NewPCG(7, 11)
	p.Uint64()
	data, err := p.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, data[:19], append([]byte("xxxx"), data[4:]...)} {
		if err := p.UnmarshalBinary(bad); err == nil {
			t.Fatal("expected error")
		}
		after, err := p.MarshalBinary()
		if err != nil || !bytes.Equal(after, data) {
			t.Fatal(err, after)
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
