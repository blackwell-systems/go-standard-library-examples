package main

import (
	"bytes"
	"errors"
	"math"
	"math/cmplx"
	"os"
	"testing"
)

func closeComplex(t *testing.T, got, want complex128, tol float64) {
	t.Helper()
	err := cmplx.Abs(got - want)
	if math.IsNaN(err) || err > tol {
		t.Fatal(got, want, err)
	}
}
func TestComplex(t *testing.T) {
	for _, z := range []complex128{3 + 4i, -3 + 4i, -3 - 4i, 3 - 4i, 0.5 + 0.25i, -0.5 - 0.25i} {
		r, p := cmplx.Polar(z)
		closeComplex(t, cmplx.Rect(r, p), z, 4e-14)
		closeComplex(t, cmplx.Sqrt(z)*cmplx.Sqrt(z), z, 4e-14)
		closeComplex(t, cmplx.Exp(cmplx.Log(z)), z, 4e-14)
		closeComplex(t, cmplx.Conj(cmplx.Conj(z)), z, 0)
		closeComplex(t, cmplx.Pow(z, 2), z*z, 5e-14)
		closeComplex(t, cmplx.Tan(z), cmplx.Sin(z)/cmplx.Cos(z), 5e-14)
	}
	for _, sign := range []float64{1, -1} {
		z := complex(-4, math.Copysign(0, sign))
		s := cmplx.Sqrt(z)
		if real(s) != 0 || imag(s) != sign*2 {
			t.Fatal(z, s)
		}
		closeComplex(t, cmplx.Log(z), complex(math.Log(4), sign*math.Pi), 2e-15)
		closeComplex(t, cmplx.Pow(z, 0.5), complex(0, sign*2), 3e-15)
		t.Logf("branch %g: phase=%g sqrt=%v log=%v pow=%v", sign, cmplx.Phase(z), s, cmplx.Log(z), cmplx.Pow(z, 0.5))
	}
	for _, tc := range []struct {
		z        complex128
		inf, nan bool
	}{{complex(math.Inf(1), math.NaN()), true, false}, {complex(math.NaN(), math.Inf(-1)), true, false}, {complex(math.NaN(), 0), false, true}, {cmplx.NaN(), false, true}, {cmplx.Inf(), true, false}, {0, false, false}} {
		if cmplx.IsInf(tc.z) != tc.inf || cmplx.IsNaN(tc.z) != tc.nan {
			t.Fatal(tc)
		}
	}
	z := complex(0.25, 2*math.Pi+0.25)
	closeComplex(t, cmplx.Log(cmplx.Exp(z)), complex(0.25, 0.25), 3e-15)
}
func TestIndependentGeometry(t *testing.T) {
	z := complex(3, 4)
	closeComplex(t, complex(cmplx.Abs(z), 0), 5, 1e-14)
	closeComplex(t, cmplx.Conj(z), 3-4i, 0)
	closeComplex(t, cmplx.Sin(complex(0, 0)), 0, 0)
	closeComplex(t, cmplx.Cos(complex(0, 0)), 1, 0)
	closeComplex(t, cmplx.Tan(complex(math.Pi/4, 0)), 1, 1e-14)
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
	for k := 1; k <= 4; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
