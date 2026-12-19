package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"testing"
)

func TestSmallArguments(t *testing.T) {
	for _, x := range []float64{0x1p-54, -0x1p-54} {
		if math.Exp(x)-1 != 0 || math.Log(1+x) != 0 {
			t.Fatal("expected cancellation", x)
		}
		// At this scale the second-order correction is smaller
		// than binary64 relative spacing. Allow a few ulps.
		for _, got := range []float64{math.Expm1(x), math.Log1p(x)} {
			if math.IsNaN(got) || math.Abs(got/x-1) > 0x1p-50 {
				t.Fatal(x, got)
			}
		}
	}
}

func TestMagnitude(t *testing.T) {
	for _, x := range []float64{1e308, 1e-300} {
		got := math.Hypot(x, x)
		want := math.Sqrt2
		if math.IsNaN(got) || math.Abs(got/x-want) > 4e-15 {
			t.Fatal(x, got)
		}
	}
	large := 1e308
	if !math.IsInf(math.Sqrt(large*large+large*large), 1) {
		t.Fatal("expected overflow")
	}
	if math.Hypot(3, 4) != 5 || !math.IsInf(math.Hypot(math.Inf(1), math.NaN()), 1) {
		t.Fatal("hypot contract")
	}
}

func TestFusedRounding(t *testing.T) {
	for _, sign := range []float64{1, -1} {
		p, q := sign*(1+0x1p-27), 1-0x1p-27
		if math.FMA(p, q, -sign) != -sign*0x1p-54 ||
			float64(p*q)-sign != 0 {
			t.Fatal(sign)
		}
	}
}

func TestElementaryDomains(t *testing.T) {
	neg := math.Copysign(0, -1)
	if !math.IsNaN(math.Sqrt(-1)) || math.Cbrt(-8) != -2 ||
		!math.IsNaN(math.Log(-1)) || !math.IsInf(math.Log(0), -1) ||
		!math.IsInf(math.Log1p(-1), -1) || !math.IsNaN(math.Log1p(-2)) ||
		!math.IsInf(math.Exp(math.Inf(1)), 1) || math.Exp(math.Inf(-1)) != 0 ||
		!math.Signbit(math.Sqrt(neg)) || !math.Signbit(math.Log1p(neg)) {
		t.Fatal("elementary domains")
	}
}

func TestPowerContracts(t *testing.T) {
	neg := math.Copysign(0, -1)
	if math.Pow(math.NaN(), 0) != 1 || math.Pow(1, math.NaN()) != 1 ||
		!math.IsInf(math.Pow(neg, -3), -1) || !math.IsInf(math.Pow(neg, -2), 1) ||
		!math.IsNaN(math.Pow(-2, 0.5)) {
		t.Fatal("power special cases")
	}
	n := int64(1<<53 + 1)
	if n%2 != 1 || math.Pow(-1, float64(n)) != 1 {
		t.Fatal("exponent representation loss")
	}
	if math.Exp2(10) != 1024 || math.Pow10(3) != 1000 ||
		math.Log2(1024) != 10 || math.Abs(math.Log10(1000)-3) > 1e-14 {
		t.Fatal("base conversions")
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
	failAt int
	calls  int
	err    error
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
