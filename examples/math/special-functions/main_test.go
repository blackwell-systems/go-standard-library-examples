package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"testing"
)

func near(t *testing.T, got, want, tol float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tol {
		t.Fatalf("got %.17g, want %.17g within %g", got, want, tol)
	}
}

func TestErrorFunctions(t *testing.T) {
	// High-precision reference, independent of the Go implementation.
	const want = 2.151973671249891311659335039918738463048e-17
	got := math.Erfc(6)
	near(t, got/want, 1, 5e-14)
	// Exact cancellation is a pinned implementation control.
	if 1-math.Erf(6) != 0 {
		t.Fatal("expected rounded-away tail")
	}
	for _, x := range []float64{-2, -1, -0.25, 0, 0.25, 1, 2} {
		near(t, math.Erf(x)+math.Erfc(x), 1, 4e-15)
	}
	if math.Erf(0) != 0 || math.Erfc(0) != 1 ||
		math.Erf(math.Inf(1)) != 1 || math.Erf(math.Inf(-1)) != -1 ||
		math.Erfc(math.Inf(1)) != 0 || math.Erfc(math.Inf(-1)) != 2 ||
		!math.IsNaN(math.Erf(math.NaN())) || !math.IsNaN(math.Erfc(math.NaN())) {
		t.Fatal("error function special cases")
	}
}

func TestInverseErrorFunctions(t *testing.T) {
	for _, x := range []float64{-0.9, -0.5, 0, 0.5, 0.9} {
		near(t, math.Erf(math.Erfinv(x)), x, 2e-14)
	}
	for _, x := range []float64{0.1, 0.5, 1, 1.5, 1.9} {
		near(t, math.Erfc(math.Erfcinv(x)), x, 2e-14)
	}
	if !math.IsInf(math.Erfinv(1), 1) || !math.IsInf(math.Erfinv(-1), -1) ||
		!math.IsInf(math.Erfcinv(0), 1) || !math.IsInf(math.Erfcinv(2), -1) ||
		!math.IsNaN(math.Erfinv(2)) || !math.IsNaN(math.Erfinv(-2)) ||
		!math.IsNaN(math.Erfcinv(-1)) || !math.IsNaN(math.Erfcinv(3)) {
		t.Fatal("inverse error function domain")
	}
}

func TestGammaRecurrence(t *testing.T) {
	// Factorials give independent exact references at these integers.
	f := 1.0
	for n := 1; n <= 10; n++ {
		if n > 1 {
			f *= float64(n - 1)
		}
		near(t, math.Gamma(float64(n))/f, 1, 8e-15)
	}
	near(t, math.Gamma(0.5), math.SqrtPi, 8e-15)
	near(t, math.Gamma(-0.5), -2*math.SqrtPi, 8e-15)
	near(t, math.Gamma(-1.5), 4*math.SqrtPi/3, 8e-15)
}

func TestLogGamma(t *testing.T) {
	for _, tc := range []struct {
		x, g float64
		sign int
	}{
		{0.5, math.SqrtPi, 1},
		{-0.5, -2 * math.SqrtPi, -1},
		{-1.5, 4 * math.SqrtPi / 3, 1},
		{5, 24, 1},
	} {
		l, sign := math.Lgamma(tc.x)
		if sign != tc.sign {
			t.Fatal(tc.x, sign)
		}
		near(t, float64(sign)*math.Exp(l)/tc.g, 1, 8e-15)
	}
	const want = 711.714725802290006953521780627031219623
	l, sign := math.Lgamma(172)
	near(t, l, want, 3e-12)
	if sign != 1 || !math.IsInf(math.Gamma(172), 1) {
		t.Fatal(l, sign)
	}
}

func TestGammaSpecialValues(t *testing.T) {
	neg := math.Copysign(0, -1)
	if !math.IsInf(math.Gamma(0), 1) || !math.IsInf(math.Gamma(neg), -1) ||
		!math.IsNaN(math.Gamma(-2)) || !math.IsNaN(math.Gamma(math.Inf(-1))) ||
		!math.IsNaN(math.Gamma(math.NaN())) || !math.IsInf(math.Gamma(math.Inf(1)), 1) {
		t.Fatal("Gamma")
	}
	for _, x := range []float64{0, neg, -2, math.Inf(1)} {
		l, _ := math.Lgamma(x)
		if !math.IsInf(l, 1) {
			t.Fatal(x, l)
		}
	}
	l, _ := math.Lgamma(math.Inf(-1))
	if !math.IsInf(l, -1) {
		t.Fatal(l)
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
	for k := 1; k <= 3; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
