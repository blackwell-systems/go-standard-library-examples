package main

import (
	"bytes"
	"errors"
	"math/big"
	"math/rand/v2"
	"os"
	"testing"
)

// Use whole-integer arithmetic, not the generator's two-limb implementation.
func pcgOracle(hi, lo uint64, n int) []uint64 {
	b := new(big.Int).Lsh(big.NewInt(1), 64)
	mod := new(big.Int).Mul(b, b)
	mask := new(big.Int).Sub(b, big.NewInt(1))
	join := func(h, l uint64) *big.Int {
		return new(big.Int).Or(new(big.Int).Lsh(new(big.Int).SetUint64(h), 64), new(big.Int).SetUint64(l))
	}
	state := join(hi, lo)
	m := join(2549297995355413924, 4865540595714422341)
	c := join(6364136223846793005, 1442695040888963407)
	out := make([]uint64, n)
	for i := range out {
		state.Mod(state.Add(state.Mul(state, m), c), mod)
		h := new(big.Int).Rsh(new(big.Int).Set(state), 64)
		l := new(big.Int).And(state, mask)
		w := new(big.Int).Xor(h, new(big.Int).Rsh(new(big.Int).Set(h), 32))
		w.And(w.Mul(w, new(big.Int).SetUint64(0xda942042e4dd58b5)), mask)
		w.Xor(w, new(big.Int).Rsh(new(big.Int).Set(w), 48))
		l.SetBit(l, 0, 1)
		out[i] = w.And(w.Mul(w, l), mask).Uint64()
	}
	return out
}

func TestPCGOracle(t *testing.T) {
	for _, seed := range [][2]uint64{{0, 0}, {7, 11}, {1, 2}, {^uint64(0), ^uint64(0)}} {
		p := rand.NewPCG(seed[0], seed[1])
		for i, want := range pcgOracle(seed[0], seed[1], 512) {
			if got := p.Uint64(); got != want {
				t.Fatal(seed, i, got, want)
			}
		}
	}
}

func TestZeroAndSharedSource(t *testing.T) {
	var p rand.PCG
	fresh := rand.NewPCG(0, 0)
	for i := 0; i < 32; i++ {
		if p.Uint64() != fresh.Uint64() {
			t.Fatal(i)
		}
	}
	p.Seed(7, 11)
	fresh.Seed(7, 11)
	a, b := rand.New(&p), rand.New(&p)
	for i := 0; i < 32; i++ {
		if a.Uint64() != fresh.Uint64() || b.Uint64() != fresh.Uint64() {
			t.Fatal(i)
		}
	}
}

func TestChaChaReset(t *testing.T) {
	for _, seed := range [][32]byte{{}, {1}, {255, 3, 7}} {
		a, b := rand.NewChaCha8(seed), rand.NewChaCha8(seed)
		for i := 0; i < 1024; i++ {
			if a.Uint64() != b.Uint64() {
				t.Fatal(i)
			}
		}
		a.Seed(seed)
		b = rand.NewChaCha8(seed)
		if a.Uint64() != b.Uint64() {
			t.Fatal("reset")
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
	for k := 1; k <= 5; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
