package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"os"
	"testing"
)

func TestNormalization(t *testing.T) {
	for _, tc := range []struct{ n, d, wn, wd int64 }{{-2, -4, 1, 2}, {2, -4, -1, 2}, {0, -3, 0, 1}, {3, 12, 1, 4}} {
		r := new(big.Rat).SetFrac(big.NewInt(tc.n), big.NewInt(tc.d))
		if r.Num().Int64() != tc.wn || r.Denom().Int64() != tc.wd || r.Cmp(new(big.Rat).SetFrac64(tc.n, tc.d)) != 0 {
			t.Fatal(tc, r)
		}
	}
	var r big.Rat
	if r.SetInt(big.NewInt(-3)).RatString() != "-3" || r.Sign() != -1 || !r.IsInt() {
		t.Fatal(&r)
	}
	if r.SetInt64(5).RatString() != "5" || r.SetUint64(math.MaxUint64).RatString() != "18446744073709551615" {
		t.Fatal(&r)
	}
}
func checkFraction(t *testing.T, r *big.Rat, n, d int64) {
	t.Helper()
	// Cross multiplication avoids normalizing with the tested API.
	if r.Num().Int64()*d != n*r.Denom().Int64() || r.Denom().Sign() <= 0 {
		t.Fatal(r, n, d)
	}
}
func TestRationalArithmetic(t *testing.T) {
	var z big.Rat
	for a := int64(-6); a <= 6; a++ {
		for b := int64(1); b <= 6; b++ {
			for c := int64(-6); c <= 6; c++ {
				for d := int64(1); d <= 6; d++ {
					x, y := big.NewRat(a, b), big.NewRat(c, d)
					checkFraction(t, z.Add(x, y), a*d+c*b, b*d)
					checkFraction(t, z.Sub(x, y), a*d-c*b, b*d)
					checkFraction(t, z.Mul(x, y), a*c, b*d)
					if c != 0 {
						checkFraction(t, z.Quo(x, y), a*d, b*c)
						checkFraction(t, z.Inv(y), d, c)
					}
					aa := a
					if aa < 0 {
						aa = -aa
					}
					checkFraction(t, z.Abs(x), aa, b)
					checkFraction(t, z.Neg(x), -a, b)
					sign := 0
					if a*d < c*b {
						sign = -1
					}
					if a*d > c*b {
						sign = 1
					}
					if x.Cmp(y) != sign {
						t.Fatal(x, y)
					}
				}
			}
		}
	}
}
func TestFloatBoundaries(t *testing.T) {
	exact := new(big.Rat).SetFloat64(0.1)
	if exact.RatString() != "3602879701896397/36028797018963968" {
		t.Fatal(exact)
	}
	for _, tc := range []struct {
		n, d  int64
		exact bool
	}{{1, 8, true}, {1, 10, false}, {1, 3, false}, {-1, 8, true}} {
		r := big.NewRat(tc.n, tc.d)
		f, e := r.Float64()
		g, h := r.Float32()
		if e != tc.exact || h != tc.exact || f != float64(tc.n)/float64(tc.d) || g != float32(tc.n)/float32(tc.d) {
			t.Fatal(tc, f, e, g, h)
		}
	}
	for _, x := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		if new(big.Rat).SetFloat64(x) != nil {
			t.Fatal(x)
		}
	}
}
func TestDecimalTermination(t *testing.T) {
	// Independent long-division remainder simulation for small denominators.
	for d := int64(1); d <= 100; d++ {
		for n := int64(0); n <= d; n++ {
			rem := n % d
			seen := map[int64]int{}
			digits := 0
			finite := true
			for rem != 0 {
				if first, ok := seen[rem]; ok {
					digits = first
					finite = false
					break
				}
				seen[rem] = digits
				digits++
				rem = (10 * rem) % d
			}
			got, exact := big.NewRat(n, d).FloatPrec()
			if got != digits || exact != finite {
				t.Fatal(n, d, got, exact, digits, finite)
			}
		}
	}
	if big.NewRat(1, 8).FloatString(2) != "0.13" || big.NewRat(-1, 8).FloatString(2) != "-0.13" {
		t.Fatal("decimal tie")
	}
}
func TestZeroDenominatorAndInverse(t *testing.T) {
	for _, f := range []func(){func() { new(big.Rat).SetFrac64(1, 0) }, func() { new(big.Rat).Inv(new(big.Rat)) }, func() { new(big.Rat).Quo(big.NewRat(1, 2), new(big.Rat)) }} {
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
		t.Fatalf("got %q, want %q", b.Bytes(), want)
	}
}

type failingWriter struct {
	failAt, calls int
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
	sentinel := errors.New("injected writer failure")
	for k := 1; k <= 1; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
