package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"os"
	"testing"
)

func pow2(e int) *big.Rat {
	if e >= 0 {
		return new(big.Rat).SetInt(new(big.Int).Lsh(big.NewInt(1), uint(e)))
	}
	return new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), uint(-e)))
}

func TestNarrowingBoundaries(t *testing.T) {
	// Construct exact source rationals, then compare IEEE bit patterns.
	for _, width := range []int{32, 64} {
		emin, emax, fraction := -149, 127, 23
		maxBits, infBits := uint64(0x7f7fffff), uint64(0x7f800000)
		if width == 64 {
			emin, emax, fraction = -1074, 1023, 52
			maxBits, infBits = 0x7fefffffffffffff, 0x7ff0000000000000
		}
		S := pow2(emin)
		U := pow2(emax - fraction)
		M := new(big.Rat).Sub(pow2(emax+1), U)
		N := pow2(emin + fraction)
		cases := []struct {
			x    *big.Rat
			bits uint64
			acc  big.Accuracy
		}{
			{new(big.Rat).Mul(S, big.NewRat(1, 4)), 0, big.Below},
			{new(big.Rat).Mul(S, big.NewRat(1, 2)), 0, big.Below},
			{new(big.Rat).Mul(S, big.NewRat(3, 4)), 1, big.Above},
			{S, 1, big.Exact},
			{new(big.Rat).Sub(N, S), (1 << fraction) - 1, big.Exact},
			{new(big.Rat).Sub(N, new(big.Rat).Mul(S, big.NewRat(3, 4))), (1 << fraction) - 1, big.Below},
			{new(big.Rat).Sub(N, new(big.Rat).Mul(S, big.NewRat(1, 2))), 1 << fraction, big.Above},
			{N, 1 << fraction, big.Exact},
			{M, maxBits, big.Exact},
			{new(big.Rat).Add(M, new(big.Rat).Mul(U, big.NewRat(1, 4))), maxBits, big.Below},
			{new(big.Rat).Add(M, new(big.Rat).Mul(U, big.NewRat(1, 2))), infBits, big.Above},
			{new(big.Rat).Add(M, new(big.Rat).Mul(U, big.NewRat(3, 4))), infBits, big.Above},
		}
		for _, tc := range cases {
			for _, sign := range []int64{1, -1} {
				x := new(big.Rat).Mul(tc.x, big.NewRat(sign, 1))
				z := new(big.Float).SetPrec(128).SetMode(big.ToZero).SetRat(x)
				stored, _ := z.Rat(nil)
				if stored.Cmp(x) != 0 {
					t.Fatal("oracle input rounded")
				}
				var got uint64
				var acc big.Accuracy
				if width == 32 {
					f, a := z.Float32()
					got, acc = uint64(math.Float32bits(f)), a
				} else {
					f, a := z.Float64()
					got, acc = math.Float64bits(f), a
				}
				want, wa := tc.bits, tc.acc
				if sign < 0 {
					want |= uint64(1) << (width - 1)
					wa = -wa
				}
				if got != want || acc != wa {
					t.Fatalf("width=%d sign=%d got %x/%s want %x/%s", width, sign, got, acc, want, wa)
				}
				after, _ := z.Rat(nil)
				if after.Cmp(x) != 0 || z.Acc() != big.Exact || z.Prec() != 128 || z.Mode() != big.ToZero {
					t.Fatal("source changed")
				}
			}
		}
	}
}

func TestArithmetic(t *testing.T) {
	// Exact small dyadic arithmetic; avoid approximate reference division.
	for a := int64(-12); a <= 12; a++ {
		for b := int64(-12); b <= 12; b++ {
			x, y := new(big.Float).SetRat(big.NewRat(a, 4)), new(big.Float).SetRat(big.NewRat(b, 4))
			for _, tc := range []struct {
				f    *big.Float
				want *big.Rat
			}{
				{new(big.Float).Add(x, y), big.NewRat(a+b, 4)},
				{new(big.Float).Sub(x, y), big.NewRat(a-b, 4)},
				{new(big.Float).Mul(x, y), big.NewRat(a*b, 16)},
			} {
				got, acc := tc.f.Rat(nil)
				if got.Cmp(tc.want) != 0 || acc != big.Exact || tc.f.Acc() != big.Exact {
					t.Fatal(a, b, got, tc.want)
				}
			}
			if b != 0 {
				z := new(big.Float).SetPrec(128).Quo(x, y)
				got, _ := z.Rat(nil)
				want := big.NewRat(a, b)
				delta := new(big.Rat).Sub(got, want)
				if delta.Sign() < 0 {
					delta.Neg(delta)
				}
				if delta.Cmp(pow2(-120)) > 0 {
					t.Fatal(a, b, delta)
				}
				if z.Acc() != big.Accuracy(got.Cmp(want)) {
					t.Fatal("accuracy", a, b)
				}
			}
		}
	}
	for i := int64(0); i <= 64; i++ {
		z := new(big.Float).SetPrec(128).Sqrt(new(big.Float).SetInt64(i * i))
		got, _ := z.Int(nil)
		if got.Int64() != i || z.Acc() != big.Exact {
			t.Fatal(i)
		}
	}
	x := new(big.Float).SetInt64(-7)
	if new(big.Float).Abs(x).Cmp(big.NewFloat(7)) != 0 || new(big.Float).Neg(x).Cmp(big.NewFloat(7)) != 0 {
		t.Fatal("sign ops")
	}
}

func TestParsing(t *testing.T) {
	for _, tc := range []struct {
		s    string
		base int
		want *big.Rat
	}{{"0x1.8p1", 16, big.NewRat(3, 1)}, {"0b1.01p2", 2, big.NewRat(5, 1)}, {"0o1.4", 8, big.NewRat(3, 2)}, {"0x_1.8p1", 16, big.NewRat(3, 1)}, {"010", 10, big.NewRat(10, 1)}} {
		f, b, e := big.ParseFloat(tc.s, 0, 128, big.ToNearestEven)
		if e != nil || b != tc.base {
			t.Fatal(tc.s, b, e)
		}
		r, _ := f.Rat(nil)
		if r.Cmp(tc.want) != 0 {
			t.Fatal(tc.s, r)
		}
	}
	for _, s := range []string{"1.25junk", "0x_", "1__2", "NaN", " 1"} {
		f, ok := new(big.Float).SetString(s)
		if f != nil || ok {
			t.Fatal(s)
		}
		// A trailing-input error may return a non-nil pointer on the
		// examined implementation. Admission depends on the error.
		_, _, err := new(big.Float).Parse(s, 0)
		if err == nil {
			t.Fatal(s, err)
		}
	}
	z := new(big.Float).SetPrec(128)
	f, ok := z.SetString("0.1")
	if !ok || f != z || z.Cmp(new(big.Float).SetPrec(128).SetFloat64(0.1)) >= 0 {
		t.Fatal("decimal parse")
	}
	if f, _, e := big.ParseFloat("-Inf", 0, 128, big.ToNearestEven); e != nil || !f.IsInf() || !f.Signbit() {
		t.Fatal(f, e)
	}
}

func TestConversions(t *testing.T) {
	for _, tc := range []struct {
		x  *big.Float
		i  int64
		ia big.Accuracy
		u  uint64
		ua big.Accuracy
	}{
		{big.NewFloat(-2.75), -2, big.Above, 0, big.Above},
		// Fractional Uint64 accuracy can be wrong on this implementation.
		// The independent probe retains that discrepancy; this row exercises
		// a fraction below one, where the documented result is observed.
		{big.NewFloat(0.75), 0, big.Below, 0, big.Below},
		{big.NewFloat(2), 2, big.Exact, 2, big.Exact},
		{new(big.Float).SetInt64(math.MinInt64), math.MinInt64, big.Exact, 0, big.Above},
		{new(big.Float).SetUint64(math.MaxUint64), math.MaxInt64, big.Below, math.MaxUint64, big.Exact},
		{new(big.Float).SetInf(false), math.MaxInt64, big.Below, math.MaxUint64, big.Below},
		{new(big.Float).SetInf(true), math.MinInt64, big.Above, 0, big.Above},
	} {
		i, ia := tc.x.Int64()
		u, ua := tc.x.Uint64()
		if i != tc.i || ia != tc.ia || u != tc.u || ua != tc.ua {
			t.Fatal(tc, i, ia, u, ua)
		}
		if tc.x.IsInf() {
			i, _ := tc.x.Int(nil)
			r, _ := tc.x.Rat(nil)
			if i != nil || r != nil {
				t.Fatal("infinity converted")
			}
		}
	}
	z := new(big.Float).SetInt(new(big.Int).Lsh(big.NewInt(1), 90))
	if z.Prec() < 91 || z.Acc() != big.Exact {
		t.Fatal(z.Prec(), z.Acc())
	}
	i := big.NewInt(99)
	r := big.NewRat(99, 1)
	v := big.NewFloat(-2.75)
	got, acc := v.Int(i)
	rr, ra := v.Rat(r)
	if got != i || i.Int64() != -2 || acc != big.Above || rr != r || r.Cmp(big.NewRat(-11, 4)) != 0 || ra != big.Exact {
		t.Fatal("reuse")
	}
}

func TestInvalidSqrt(t *testing.T) {
	defer func() {
		if _, ok := recover().(big.ErrNaN); !ok {
			t.Error("want ErrNaN")
		}
	}()
	new(big.Float).Sqrt(big.NewFloat(-1))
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
	for k := 1; k <= 4; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
