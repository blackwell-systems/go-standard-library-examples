package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"os"
	"testing"
)

// The bounded grid uses only exact small integer arithmetic to identify
// the binary lattice and the rounded rational. No big.Float oracle.
func oracle(num, den, p int64, mode big.RoundingMode) *big.Rat {
	a := num
	if a < 0 {
		a = -a
	}
	// Normalize a/den into [1,2) while tracking the exponent.
	n, d, e := a, den, int64(0)
	for n < d {
		n *= 2
		e--
	}
	for n >= 2*d {
		d *= 2
		e++
	}
	n <<= uint(p - 1)
	q, r := n/d, n%d
	inc := false
	if r != 0 {
		switch mode {
		case big.ToNearestEven:
			inc = 2*r > d || 2*r == d && q%2 != 0
		case big.ToNearestAway:
			inc = 2*r >= d
		case big.ToZero:
			inc = false
		case big.AwayFromZero:
			inc = true
		case big.ToNegativeInf:
			inc = num < 0
		case big.ToPositiveInf:
			inc = num > 0
		}
	}
	if inc {
		q++
	}
	if num < 0 {
		q = -q
	}
	shift := e - p + 1
	if shift >= 0 {
		return big.NewRat(q<<uint(shift), 1)
	}
	return big.NewRat(q, 1<<uint(-shift))
}

func TestRoundingOracle(t *testing.T) {
	count := 0
	for p := int64(2); p <= 8; p++ {
		for n := int64(-33); n <= 33; n++ {
			if n == 0 {
				continue
			}
			for _, d := range []int64{3, 7, 8, 9, 16, 19, 32} {
				x := big.NewRat(n, d)
				for _, mode := range []big.RoundingMode{big.ToNearestEven, big.ToNearestAway, big.ToZero, big.AwayFromZero, big.ToNegativeInf, big.ToPositiveInf} {
					f := new(big.Float).SetPrec(uint(p)).SetMode(mode).SetRat(x)
					got, acc := f.Rat(nil)
					want := oracle(n, d, p, mode)
					if acc != big.Exact || got.Cmp(want) != 0 || f.Acc() != big.Accuracy(want.Cmp(x)) {
						t.Fatalf("p=%d x=%s mode=%s got=%s/%s want=%s", p, x, mode, got, f.Acc(), want)
					}
					count++
				}
			}
		}
	}
	t.Logf("%d exact rational/accuracy comparisons", count)
}

func TestPrecisionHistory(t *testing.T) {
	x := big.NewRat(37, 32)
	direct := new(big.Float).SetPrec(3).SetRat(x)
	staged := new(big.Float).SetPrec(4).SetRat(x)
	if direct.Cmp(big.NewFloat(1.25)) != 0 || direct.Acc() != big.Above || staged.Cmp(big.NewFloat(1.125)) != 0 || staged.Acc() != big.Below {
		t.Fatal(direct, staged)
	}
	staged.SetPrec(3)
	if staged.Cmp(big.NewFloat(1)) != 0 || staged.Acc() != big.Below {
		t.Fatal(staged, staged.Acc())
	}
	for _, n := range []int64{-7, 7} {
		f := new(big.Float).SetPrec(4).SetRat(big.NewRat(n, 6))
		saved, _ := f.Rat(nil)
		f.SetPrec(12)
		got, _ := f.Rat(nil)
		if got.Cmp(saved) != 0 || f.Acc() != big.Exact {
			t.Fatal(f)
		}
		f.SetMode(big.ToZero)
		if f.Mode() != big.ToZero || f.Acc() != big.Exact {
			t.Fatal(f.Mode(), f.Acc())
		}
	}
}
func TestMantissaAndPolicy(t *testing.T) {
	for _, x := range []float64{-8, -1.25, -0.125, 0, 0.125, 1.25, 8} {
		f := new(big.Float).SetPrec(12).SetFloat64(x)
		var m big.Float
		e := f.MantExp(&m)
		a := new(big.Float).Abs(&m)
		if x != 0 && (a.Cmp(big.NewFloat(.5)) < 0 || a.Cmp(big.NewFloat(1)) >= 0) {
			t.Fatal(x, &m, e)
		}
		g := new(big.Float).SetMantExp(&m, e)
		if g.Cmp(f) != 0 || f.Sign() != int(math.Copysign(1, x)) && x != 0 {
			t.Fatal(x, g, f)
		}
		if f.IsInt() != (math.Trunc(x) == x) || f.MinPrec() > f.Prec() {
			t.Fatal(x, f.MinPrec())
		}
	}
	var f big.Float
	if f.Sign() != 0 || f.Prec() != 0 || f.Signbit() || f.IsInf() {
		t.Fatal(&f)
	}
	f.SetFloat64(math.Copysign(0, -1))
	if f.Sign() != 0 || !f.Signbit() {
		t.Fatal(&f)
	}
	f.SetInf(true)
	if !f.IsInf() || !f.Signbit() || f.Sign() != -1 {
		t.Fatal(&f)
	}
	if big.MaxPrec <= 0 || big.MinExp >= 0 || big.MaxExp <= 0 {
		t.Fatal("limits")
	}
}
func TestNaNPanic(t *testing.T) {
	for _, op := range []func(){func() { new(big.Float).SetFloat64(math.NaN()) }, func() { new(big.Float).Quo(big.NewFloat(0), big.NewFloat(0)) }} {
		func() {
			defer func() {
				v := recover()
				e, ok := v.(big.ErrNaN)
				if !ok || e.Error() == "" {
					t.Errorf("panic=%v", v)
				}
			}()
			op()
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
