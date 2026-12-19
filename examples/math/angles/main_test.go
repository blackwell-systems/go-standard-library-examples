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

func TestQuadrants(t *testing.T) {
	for _, tc := range []struct {
		x, y, turns float64
	}{
		{1, 1, 0.25}, {-1, 1, 0.75},
		{-1, -1, -0.75}, {1, -1, -0.25},
		{0, 1, 0.5}, {0, -1, -0.5},
	} {
		near(t, math.Atan2(tc.y, tc.x), tc.turns*math.Pi, 2e-15)
	}
}

func TestSignedAxes(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, y := range []float64{0, neg} {
		for _, x := range []float64{0, 1} {
			if math.Float64bits(math.Atan2(y, x)) != math.Float64bits(y) {
				t.Fatal(x, y)
			}
		}
		for _, x := range []float64{neg, -1} {
			near(t, math.Atan2(y, x), math.Copysign(math.Pi, y), 2e-15)
		}
	}
}

func TestCircularFunctions(t *testing.T) {
	for _, x := range []float64{-3, -1, -0.25, 0, 0.25, 1, 3} {
		s, c := math.Sincos(x)
		near(t, s, math.Sin(x), 2e-15)
		near(t, c, math.Cos(x), 2e-15)
		near(t, s*s+c*c, 1, 4e-15)
	}
	for _, x := range []float64{-1, -0.5, 0, 0.5, 1} {
		near(t, math.Sin(math.Asin(x)), x, 4e-15)
		near(t, math.Cos(math.Acos(x)), x, 4e-15)
		near(t, math.Tan(math.Atan(x)), x, 4e-15)
	}
	near(t, math.Asin(1), math.Pi/2, 2e-15)
	near(t, math.Acos(-1), math.Pi, 2e-15)
}

func TestCircularSpecialValues(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, f := range []func(float64) float64{math.Sin, math.Tan, math.Asin, math.Atan} {
		if !math.Signbit(f(neg)) || f(neg) != 0 {
			t.Fatal("negative zero")
		}
	}
	for _, f := range []func(float64) float64{math.Sin, math.Cos, math.Tan} {
		if !math.IsNaN(f(math.Inf(1))) || !math.IsNaN(f(math.Inf(-1))) {
			t.Fatal("infinite angle")
		}
	}
	for _, x := range []float64{math.Nextafter(1, 2), math.Nextafter(-1, -2)} {
		if !math.IsNaN(math.Asin(x)) || !math.IsNaN(math.Acos(x)) {
			t.Fatal(x)
		}
	}
	if !math.IsNaN(math.Atan2(math.NaN(), 1)) {
		t.Fatal("NaN")
	}
}

func TestHyperbolicFunctions(t *testing.T) {
	for _, x := range []float64{-2, -0.75, 0, 0.75, 2} {
		s, c := math.Sinh(x), math.Cosh(x)
		near(t, c*c-s*s, 1, 3e-14)
		near(t, math.Asinh(s), x, 8e-15)
		near(t, math.Acosh(c), math.Abs(x), 8e-15)
		near(t, math.Atanh(math.Tanh(x)), x, 8e-15)
	}
}

func TestHyperbolicSpecialValues(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, f := range []func(float64) float64{math.Sinh, math.Tanh, math.Asinh, math.Atanh} {
		if f(neg) != 0 || !math.Signbit(f(neg)) {
			t.Fatal("negative zero")
		}
	}
	if math.Cosh(neg) != 1 || !math.IsNaN(math.Acosh(0.5)) ||
		!math.IsNaN(math.Atanh(2)) || !math.IsNaN(math.Atanh(-2)) ||
		!math.IsInf(math.Atanh(1), 1) || !math.IsInf(math.Atanh(-1), -1) ||
		math.Tanh(math.Inf(1)) != 1 || math.Tanh(math.Inf(-1)) != -1 ||
		!math.IsInf(math.Asinh(math.Inf(-1)), -1) || !math.IsInf(math.Acosh(math.Inf(1)), 1) {
		t.Fatal("hyperbolic special cases")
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
	for k := 1; k <= 6; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
