package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"testing"
)

func TestBoundsOracle(t *testing.T) {
	// Exact products with a 65-bit modulus; compare numeric result and
	// edition-specific source consumption separately.
	b := new(big.Int).Lsh(big.NewInt(1), 64)
	max := ^uint64(0)
	bounds := []uint64{1, 2, 3, 4, 7, 8, 10, 255, 256, 257, 65535, 65536, 65537, 1<<31 - 1, 1 << 31, 1<<31 + 1, 1<<32 - 1, 1 << 32, 1<<32 + 1, 1<<53 - 1, 1 << 53, 1<<53 + 1, 1<<63 - 1, 1 << 63, 1<<63 + 1, max - 1, max}
	for _, n := range bounds {
		nBig := new(big.Int).SetUint64(n)
		threshold := new(big.Int).Mod(b, nBig).Uint64()
		words := map[uint64]bool{0: true, 1: true, 2: true, 3: true, max: true, max - 1: true, max / 2: true, 1 << 63: true, threshold: true}
		if threshold > 0 {
			words[threshold-1] = true
		}
		if threshold < max {
			words[threshold+1] = true
		}
		for _, k := range []uint64{1, n / 2, n - 1} {
			center := new(big.Int).Quo(new(big.Int).Mul(new(big.Int).SetUint64(k), b), nBig)
			for _, delta := range []int64{-1, 0, 1} {
				x := new(big.Int).Add(center, big.NewInt(delta))
				if x.IsUint64() {
					words[x.Uint64()] = true
				}
			}
		}
		for x := range words {
			s := &scriptedSource{words: []uint64{x, max}}
			got := rand.New(s).Uint64N(n)
			want, draws := x%n, 1
			if n&(n-1) != 0 {
				q, rem := new(big.Int), new(big.Int)
				q.QuoRem(new(big.Int).Mul(new(big.Int).SetUint64(x), nBig), b, rem)
				if rem.Uint64() < threshold {
					draws++
					q.Quo(new(big.Int).Mul(new(big.Int).SetUint64(max), nBig), b)
				}
				want = q.Uint64()
			}
			if got != want || s.calls != draws || got >= n {
				t.Fatal(n, x, got, want, s.calls, draws)
			}
		}
	}
}

func TestFiniteSampleSpaces(t *testing.T) {
	for w := uint(1); w <= 10; w++ {
		b := 1 << w
		for n := 1; n <= b; n++ {
			modulo, multiply := make([]int, n), make([]int, n)
			for x := 0; x < b; x++ {
				if x < b-b%n {
					modulo[x%n]++
				}
				if x*n%b >= b%n {
					multiply[x*n/b]++
				}
			}
			for i := range modulo {
				if modulo[i] != b/n || multiply[i] != b/n {
					t.Fatal(w, n, i, modulo[i], multiply[i])
				}
			}
		}
	}
}

func TestGenericAndWidthFamilies(t *testing.T) {
	type Count int16
	type Index uint8
	r := rand.New(rand.NewPCG(7, 11))
	for i := 0; i < 512; i++ {
		var a Count = r.N(Count(7))
		var b Index = r.N[Index](7)
		var c Count = rand.N(Count(7))
		if a < 0 || a >= 7 || b >= 7 || c < 0 || c >= 7 {
			t.Fatal(a, b, c)
		}
		if r.Int() < 0 || r.Int32() < 0 || r.Int64() < 0 || rand.Int() < 0 || rand.Int32() < 0 || rand.Int64() < 0 {
			t.Fatal("signed range")
		}
		_ = r.Uint()
		_ = r.Uint32()
		_ = r.Uint64()
		_ = rand.Uint()
		_ = rand.Uint32()
		_ = rand.Uint64()
		for _, v := range []uint64{uint64(r.IntN(7)), uint64(r.Int32N(7)), uint64(r.Int64N(7)), uint64(r.UintN(7)), uint64(r.Uint32N(7)), r.Uint64N(7), uint64(rand.IntN(7)), uint64(rand.Int32N(7)), uint64(rand.Int64N(7)), uint64(rand.UintN(7)), uint64(rand.Uint32N(7)), rand.Uint64N(7)} {
			if v >= 7 {
				t.Fatal(v)
			}
		}
	}
	if r.N(1) != 0 || rand.N(1) != 0 || r.Uint64N(1) != 0 {
		t.Fatal("singleton")
	}
}

func TestInvalidBounds(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 11))
	for _, f := range []func(){
		func() { r.IntN(0) }, func() { r.Int32N(-1) }, func() { r.Int64N(0) },
		func() { r.UintN(0) }, func() { r.Uint32N(0) }, func() { r.Uint64N(0) },
		func() { r.N(-1) }, func() { rand.N(0) },
		func() { rand.IntN(-1) }, func() { rand.Int32N(0) }, func() { rand.Int64N(-1) },
		func() { rand.UintN(0) }, func() { rand.Uint32N(0) }, func() { rand.Uint64N(0) },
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

func TestFloatGrid(t *testing.T) {
	cases := []struct {
		word, bits64 uint64
		bits32       uint32
	}{
		{0, 0, 0},
		{1, 0x3ca0000000000000, 0},
		{0x100000000, 0x3ea0000000000000, 0x33800000},
		{0x10000000000, 0x3f20000000000000, 0x37800000},
		{0x20000000000000, 0, 0x3e000000},
		{^uint64(0), 0x3fefffffffffffff, 0x3f7fffff},
	}
	for _, tc := range cases {
		s := &scriptedSource{words: []uint64{tc.word, tc.word}}
		r := rand.New(s)
		if a, b := math.Float64bits(r.Float64()), math.Float32bits(r.Float32()); a != tc.bits64 || b != tc.bits32 || s.calls != 2 {
			t.Fatal(tc, a, b, s.calls)
		}
	}
	for i := 0; i < 512; i++ {
		x, y := rand.Float64(), rand.Float32()
		if !(x >= 0 && x < 1 && y >= 0 && y < 1) {
			t.Fatal(x, y)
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
	for k := 1; k <= 3; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
