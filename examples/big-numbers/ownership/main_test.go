package main

import (
	"bytes"
	"errors"
	"math/big"
	"os"
	"testing"
)

func TestZeroValues(t *testing.T) {
	var i big.Int
	var r big.Rat
	var f big.Float
	if i.Sign() != 0 || r.Sign() != 0 || r.Denom().Cmp(big.NewInt(1)) != 0 || f.Sign() != 0 || f.Prec() != 0 {
		t.Fatal("zero values")
	}
	if big.NewFloat(0).Sign() != 0 {
		t.Fatal("NewFloat")
	}
}

func TestIntOwnership(t *testing.T) {
	for _, a := range []int64{-7, 0, 7} {
		for _, b := range []int64{-5, 0, 5} {
			x, y := big.NewInt(a), big.NewInt(b)
			z := new(big.Int).Add(x, y)
			independent := new(big.Int).Set(x)
			alias := x
			if z.Int64() != a+b || x.Int64() != a || y.Int64() != b {
				t.Fatal(a, b)
			}
			if x.Add(x, y) != x || alias.Int64() != a+b || independent.Int64() != a || y.Int64() != b {
				t.Fatal(a, b)
			}
			z.SetInt64(99)
			if x.Int64() != a+b {
				t.Fatal("separate result")
			}
		}
	}
}

func TestRatOwnership(t *testing.T) {
	a := big.NewRat(1, 3)
	b := new(big.Rat).Set(a)
	if a.Add(a, big.NewRat(1, 6)) != a || a.RatString() != "1/2" || b.RatString() != "1/3" {
		t.Fatal(a, b)
	}
}

func TestFloatCopyPolicy(t *testing.T) {
	f := new(big.Float).SetPrec(3).SetRat(big.NewRat(21, 16))
	if f.Acc() != big.Below {
		t.Fatal(f.Acc())
	}
	g := new(big.Float).SetPrec(2).SetMode(big.ToPositiveInf).Set(f)
	h := new(big.Float).Copy(f)
	if g.Prec() != 2 || g.Mode() != big.ToPositiveInf || g.Acc() != big.Above || g.Cmp(big.NewFloat(1.5)) != 0 {
		t.Fatal(g, g.Acc())
	}
	if h.Prec() != 3 || h.Mode() != big.ToNearestEven || h.Acc() != big.Below || h.Cmp(f) != 0 {
		t.Fatal(h, h.Acc())
	}
	var adopted big.Float
	adopted.Set(f)
	if adopted.Prec() != 3 || adopted.Acc() != big.Exact {
		t.Fatal(adopted.Prec(), adopted.Acc())
	}
	f.SetInt64(2)
	if h.Cmp(big.NewFloat(1.25)) != 0 || g.Cmp(big.NewFloat(1.5)) != 0 || adopted.Cmp(h) != 0 {
		t.Fatal("independent copy")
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
