package main

import (
	"bytes"
	"errors"
	"math/big"
	"os"
	"testing"
)

func TestQuotientPolicies(t *testing.T) {
	for a := int64(-30); a <= 30; a++ {
		for b := int64(-15); b <= 15; b++ {
			if b == 0 {
				continue
			}
			tq, tr := a/b, a%b
			eq, er := tq, tr
			if er < 0 {
				if b > 0 {
					eq--
					er += b
				} else {
					eq++
					er -= b
				}
			}
			x, y := big.NewInt(a), big.NewInt(b)
			q, r := new(big.Int), new(big.Int)
			if qq, rr := q.QuoRem(x, y, r); qq != q || rr != r || q.Int64() != tq || r.Int64() != tr {
				t.Fatal("trunc", a, b, q, r)
			}
			if new(big.Int).Quo(x, y).Int64() != tq || new(big.Int).Rem(x, y).Int64() != tr {
				t.Fatal("single trunc", a, b)
			}
			if qq, rr := q.DivMod(x, y, r); qq != q || rr != r || q.Int64() != eq || r.Int64() != er {
				t.Fatal("euclidean", a, b, q, r)
			}
			if new(big.Int).Div(x, y).Int64() != eq || new(big.Int).Mod(x, y).Int64() != er {
				t.Fatal("single euclidean", a, b)
			}
			if a != b*eq+er || er < 0 || er >= abs(b) {
				t.Fatal("oracle invariant")
			}
		}
	}
}
func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
func TestScaledDivision(t *testing.T) {
	// Scale both operands by the same positive factor: the quotient stays
	// unchanged and the remainder scales. Expected values come from int64.
	scale := new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 97), big.NewInt(13))
	for a := int64(-30); a <= 30; a++ {
		for b := int64(-15); b <= 15; b++ {
			if b == 0 {
				continue
			}
			x, y := new(big.Int).Mul(big.NewInt(a), scale), new(big.Int).Mul(big.NewInt(b), scale)
			for _, euclidean := range []bool{false, true} {
				wq, wr := a/b, a%b
				if euclidean && wr < 0 {
					if b > 0 {
						wq--
						wr += b
					} else {
						wq++
						wr -= b
					}
				}
				q, r := new(big.Int), new(big.Int)
				if euclidean {
					q.DivMod(x, y, r)
				} else {
					q.QuoRem(x, y, r)
				}
				if q.Cmp(big.NewInt(wq)) != 0 || r.Cmp(new(big.Int).Mul(big.NewInt(wr), scale)) != 0 {
					t.Fatal(a, b, euclidean, q, r)
				}
				if new(big.Int).Add(new(big.Int).Mul(q, y), r).Cmp(x) != 0 {
					t.Fatal("reconstruction")
				}
			}
		}
	}
}
func TestReceiverAlias(t *testing.T) {
	// Only the dividend aliases the quotient destination. Remainder has
	// its own storage; the known divisor-alias discrepancy is separate.
	for _, euclidean := range []bool{false, true} {
		x, y, r := big.NewInt(-7), big.NewInt(4), new(big.Int)
		qwant, rwant := int64(-1), int64(-3)
		if euclidean {
			x.DivMod(x, y, r)
			qwant, rwant = -2, 1
		} else {
			x.QuoRem(x, y, r)
		}
		if x.Int64() != qwant || r.Int64() != rwant || y.Int64() != 4 {
			t.Fatal(euclidean, x, r, y)
		}
	}
}
func TestZeroDivisor(t *testing.T) {
	for _, op := range []func(*big.Int, *big.Int){
		func(x, y *big.Int) { new(big.Int).Quo(x, y) }, func(x, y *big.Int) { new(big.Int).Rem(x, y) },
		func(x, y *big.Int) { new(big.Int).QuoRem(x, y, new(big.Int)) }, func(x, y *big.Int) { new(big.Int).Div(x, y) },
		func(x, y *big.Int) { new(big.Int).Mod(x, y) }, func(x, y *big.Int) { new(big.Int).DivMod(x, y, new(big.Int)) },
		func(x, y *big.Int) { new(big.Int).Divide(x, y, new(big.Int), big.Trunc) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected division panic")
				}
			}()
			op(big.NewInt(7), new(big.Int))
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
	for k := 1; k <= 1; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
