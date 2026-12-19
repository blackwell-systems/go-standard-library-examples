package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"testing"
)

func TestExceptionalOrdering(t *testing.T) {
	nan, pos, neg := math.NaN(), math.Inf(1), math.Inf(-1)
	if !math.IsInf(math.Max(nan, pos), 1) || !math.IsInf(math.Max(pos, nan), 1) ||
		!math.IsInf(math.Min(nan, neg), -1) || !math.IsInf(math.Min(neg, nan), -1) {
		t.Fatal("library infinity precedence")
	}
	if !math.IsNaN(max(nan, pos)) || !math.IsNaN(min(nan, neg)) ||
		!math.IsNaN(math.Max(nan, 1)) || !math.IsNaN(math.Min(1, nan)) {
		t.Fatal("NaN precedence")
	}
	if nan == nan || nan < 0 || nan > 0 || !math.IsNaN(nan) {
		t.Fatal("NaN comparison")
	}
	if math.IsInf(pos, -1) || !math.IsInf(neg, 0) || math.IsInf(nan, 0) {
		t.Fatal("infinity classification")
	}
}

func TestZeroAndSign(t *testing.T) {
	neg := math.Copysign(0, -1)
	if neg != 0 || !math.Signbit(neg) || math.Signbit(math.Abs(neg)) ||
		math.Signbit(math.Max(neg, 0)) || !math.Signbit(math.Min(0, neg)) {
		t.Fatal("signed zero")
	}
	if math.Copysign(3, neg) != -3 || math.Copysign(-3, 0) != 3 ||
		!math.IsInf(math.Abs(math.Inf(-1)), 1) || !math.IsNaN(math.Abs(math.NaN())) {
		t.Fatal("sign and magnitude")
	}
}

func TestPositiveDifference(t *testing.T) {
	if math.Dim(7, 3) != 4 || math.Dim(3, 7) != 0 ||
		math.Signbit(math.Dim(math.Copysign(0, -1), 0)) {
		t.Fatal("finite positive difference")
	}
	if !math.IsNaN(math.Dim(math.NaN(), 1)) ||
		!math.IsNaN(math.Dim(math.Inf(1), math.Inf(1))) ||
		!math.IsInf(math.Dim(math.Inf(1), 3), 1) ||
		math.Dim(3, math.Inf(1)) != 0 {
		t.Fatal("exceptional positive difference")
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
	for k := 1; k <= 2; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}

func TestBuiltinZeroAgreement(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, pair := range [][2]float64{{neg, 0}, {0, neg}} {
		x, y := pair[0], pair[1]
		if math.Float64bits(max(x, y)) != math.Float64bits(math.Max(x, y)) ||
			math.Float64bits(min(x, y)) != math.Float64bits(math.Min(x, y)) {
			t.Fatal(pair)
		}
	}
}
