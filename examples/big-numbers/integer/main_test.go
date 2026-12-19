package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"os"
	"testing"
)

func TestArithmetic(t *testing.T) {
	for a := int64(-20); a <= 20; a++ {
		for b := int64(-20); b <= 20; b++ {
			x, y := big.NewInt(a), big.NewInt(b)
			var z big.Int
			if z.Add(x, y).Int64() != a+b || z.Sub(x, y).Int64() != a-b || z.Mul(x, y).Int64() != a*b {
				t.Fatal(a, b)
			}
			abs := a
			if abs < 0 {
				abs = -abs
			}
			ab := b
			if ab < 0 {
				ab = -ab
			}
			sign := 0
			if a < 0 {
				sign = -1
			}
			if a > 0 {
				sign = 1
			}
			if x.Sign() != sign || z.Abs(x).Int64() != abs || z.Neg(x).Int64() != -a || x.Cmp(y) != cmp(a, b) || x.CmpAbs(y) != cmp(abs, ab) {
				t.Fatal(a, b)
			}
		}
	}
}
func cmp(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func TestConversions(t *testing.T) {
	var z big.Int
	for _, x := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
		z.SetInt64(x)
		if !z.IsInt64() || z.Int64() != x || z.IsUint64() != (x >= 0) {
			t.Fatal(x)
		}
	}
	for _, x := range []uint64{0, 1, math.MaxInt64, 1 << 63, math.MaxUint64} {
		z.SetUint64(x)
		got, ok := asUint64(&z)
		if !ok || got != x || z.IsInt64() != (x <= math.MaxInt64) {
			t.Fatal(x)
		}
	}
	z.Add(&z, big.NewInt(1))
	if _, ok := asUint64(&z); ok || z.IsInt64() {
		t.Fatal(&z)
	}
	z.SetInt64(math.MinInt64)
	z.Sub(&z, big.NewInt(1))
	if z.IsInt64() || z.IsUint64() {
		t.Fatal(&z)
	}
	for _, tc := range []struct {
		x    int64
		want float64
		acc  big.Accuracy
	}{{1 << 53, 1 << 53, big.Exact}, {1<<53 + 1, 1 << 53, big.Below}, {-(1<<53 + 1), -(1 << 53), big.Above}, {1<<53 + 3, 1<<53 + 4, big.Above}} {
		f, acc := big.NewInt(tc.x).Float64()
		if f != tc.want || acc != tc.acc {
			t.Fatal(tc, f, acc)
		}
	}
}

func TestIntegerCombinations(t *testing.T) {
	// Pascal's recurrence is independent of Binomial's implementation.
	row := []int64{1}
	var z big.Int
	for n := 0; n <= 25; n++ {
		for k, want := range row {
			if z.Binomial(int64(n), int64(k)).Int64() != want {
				t.Fatal(n, k)
			}
		}
		next := make([]int64, len(row)+1)
		for k, v := range row {
			next[k] += v
			next[k+1] += v
		}
		row = next
	}
	for a := int64(-5); a <= 5; a++ {
		for b := int64(-5); b <= 5; b++ {
			want := int64(1)
			for i := a; i <= b; i++ {
				want *= i
			}
			if z.MulRange(a, b).Int64() != want {
				t.Fatal(a, b)
			}
		}
	}
	for n := int64(0); n <= 1024; n++ {
		r := z.Sqrt(big.NewInt(n)).Int64()
		if r*r > n || (r+1)*(r+1) <= n {
			t.Fatal(n, r)
		}
	}
}
func TestNegativeSqrt(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	new(big.Int).Sqrt(big.NewInt(-1))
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
	for k := 1; k <= 3; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
