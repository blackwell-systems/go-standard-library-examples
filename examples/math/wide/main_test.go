package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"math/bits"
	"os"
	"testing"
)

func I(x uint64) *big.Int { return new(big.Int).SetUint64(x) }
func exactSplit(z, B *big.Int) (uint64, uint64) {
	q, r := new(big.Int), new(big.Int)
	q.DivMod(z, B, r)
	return q.Uint64(), r.Uint64()
}
func mustPanic(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	f()
}
func TestWideArithmetic(t *testing.T) {
	for _, native := range []bool{false, true} {
		w := 64
		if native {
			w = bits.UintSize
		}
		B := new(big.Int).Lsh(big.NewInt(1), uint(w))
		mask := ^uint64(0)
		if w < 64 {
			mask = (uint64(1) << w) - 1
		}
		xs := []uint64{0, 1, 2, 3, 7, 255, 256, mask / 2, mask/2 + 1, mask - 1, mask, 0xaaaaaaaaaaaaaaaa & mask, 0x5555555555555555 & mask, 0x0123456789abcdef & mask}
		ac, sc, mc, dc, rc, pc := 0, 0, 0, 0, 0, 0
		for _, x := range xs {
			for _, y := range xs {
				for c := uint64(0); c < 2; c++ {
					sum := new(big.Int).Add(I(x), I(y))
					sum.Add(sum, I(c))
					hi, lo := exactSplit(sum, B)
					var l, h uint64
					if native {
						a, b := bits.Add(uint(x), uint(y), uint(c))
						l, h = uint64(a), uint64(b)
					} else {
						l, h = bits.Add64(x, y, c)
					}
					if l != lo || h != hi {
						t.Fatal("add", x, y, c)
					}
					ac++
					diff := new(big.Int).Sub(I(x), I(y))
					diff.Sub(diff, I(c))
					borrow := uint64(0)
					if diff.Sign() < 0 {
						borrow = 1
						diff.Add(diff, B)
					}
					if native {
						a, b := bits.Sub(uint(x), uint(y), uint(c))
						l, h = uint64(a), uint64(b)
					} else {
						l, h = bits.Sub64(x, y, c)
					}
					if l != diff.Uint64() || h != borrow {
						t.Fatal("sub", x, y, c)
					}
					sc++
				}
				hi, lo := exactSplit(new(big.Int).Mul(I(x), I(y)), B)
				var h, l uint64
				if native {
					a, b := bits.Mul(uint(x), uint(y))
					h, l = uint64(a), uint64(b)
				} else {
					h, l = bits.Mul64(x, y)
				}
				if h != hi || l != lo {
					t.Fatal("mul", x, y)
				}
				mc++
				for _, d := range xs {
					if d == 0 {
						continue
					}
					num := new(big.Int).Mul(I(x), B)
					num.Add(num, I(y))
					q, r := new(big.Int), new(big.Int)
					q.QuoRem(num, I(d), r)
					var rr uint64
					if native {
						rr = uint64(bits.Rem(uint(x), uint(y), uint(d)))
					} else {
						rr = bits.Rem64(x, y, d)
					}
					if rr != r.Uint64() {
						t.Fatal("rem", x, y, d)
					}
					rc++
					if x < d {
						var qq uint64
						if native {
							a, b := bits.Div(uint(x), uint(y), uint(d))
							qq, rr = uint64(a), uint64(b)
						} else {
							qq, rr = bits.Div64(x, y, d)
						}
						if qq != q.Uint64() || rr != r.Uint64() {
							t.Fatal("div", x, y, d)
						}
						dc++
					} else {
						if native {
							mustPanic(t, func() { bits.Div(uint(x), uint(y), uint(d)) })
						} else {
							mustPanic(t, func() { bits.Div64(x, y, d) })
						}
						pc++
					}
				}
			}
		}
		if native {
			mustPanic(t, func() { bits.Div(0, 0, 0) })
			mustPanic(t, func() { bits.Rem(0, 0, 0) })
		} else {
			mustPanic(t, func() { bits.Div64(0, 0, 0) })
			mustPanic(t, func() { bits.Rem64(0, 0, 0) })
		}
		t.Logf("native=%t width=%d add=%d sub=%d mul=%d div=%d rem=%d overflow-panics=%d zero-divisor-panics=2", native, w, ac, sc, mc, dc, rc, pc)
	}
}
func TestCounter(t *testing.T) {
	for _, tc := range []struct {
		hi, lo, delta, h, l uint64
		ok                  bool
	}{
		{7, math.MaxUint64, 1, 8, 0, true}, {0, 5, 7, 0, 12, true},
		{math.MaxUint64, math.MaxUint64, 1, 0, 0, false},
		{math.MaxUint64, 0, 1, math.MaxUint64, 1, true},
		{3, 4, 0, 3, 4, true},
	} {
		h, l, ok := addCounter(tc.hi, tc.lo, tc.delta)
		if h != tc.h || l != tc.l || ok != tc.ok {
			t.Fatal(tc, h, l, ok)
		}
	}
}
func TestCheckedDivision(t *testing.T) {
	for _, tc := range []struct {
		hi, lo, y, q, r uint64
		ok              bool
	}{
		{1, 0, 2, 1 << 63, 0, true}, {2, 0, 2, 0, 0, false}, {0, 7, 0, 0, 0, false},
		{0, 7, 3, 2, 1, true}, {0, math.MaxUint64, 1, math.MaxUint64, 0, true},
	} {
		q, r, ok := divideWord(tc.hi, tc.lo, tc.y)
		if q != tc.q || r != tc.r || ok != tc.ok {
			t.Fatal(tc, q, r, ok)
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

type failingWriter struct {
	failAt, calls int
	err           error
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.calls++
	if w.calls >= w.failAt {
		return 0, w.err
	}
	return len(p), nil
}
func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected write failure")
	for k := 1; k <= 5; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
