package main

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"os"
	"testing"
)

func checkPermutation(t *testing.T, p []int, n int) {
	t.Helper()
	if len(p) != n {
		t.Fatal(len(p), n)
	}
	seen := make([]bool, n)
	for _, v := range p {
		if v < 0 || v >= n || seen[v] {
			t.Fatal(p)
		}
		seen[v] = true
	}
}

func TestPermutations(t *testing.T) {
	for seed := uint64(0); seed < 32; seed++ {
		r := rand.New(rand.NewPCG(seed, 11))
		for n := 0; n <= 64; n++ {
			checkPermutation(t, r.Perm(n), n)
			checkPermutation(t, rand.Perm(n), n)
		}
	}
}

func TestPairedShuffle(t *testing.T) {
	for _, shuffle := range []func(int, func(int, int)){rand.New(rand.NewPCG(7, 11)).Shuffle, rand.Shuffle} {
		for n := 0; n <= 64; n++ {
			ids, values := make([]int, n), make([]int, n)
			for i := range ids {
				ids[i], values[i] = i, i%3
			}
			calls := 0
			shuffle(n, func(i, j int) {
				calls++
				ids[i], ids[j] = ids[j], ids[i]
				values[i], values[j] = values[j], values[i]
			})
			checkPermutation(t, ids, n)
			for i, id := range ids {
				if values[i] != id%3 {
					t.Fatal(ids, values)
				}
			}
			if n <= 1 && calls != 0 {
				t.Fatal(n, calls)
			}
		}
	}
}

func TestNegativeSizes(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 11))
	for _, f := range []func(){
		func() { r.Perm(-1) }, func() { rand.Perm(-1) },
		func() { r.Shuffle(-1, func(int, int) {}) },
		func() { rand.Shuffle(-1, func(int, int) {}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			f()
		}()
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
