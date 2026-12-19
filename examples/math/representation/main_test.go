package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"testing"
)

func TestExactRepresentations(t *testing.T) {
	for _, word := range []uint64{0, 1, 0x000fffffffffffff, 0x0010000000000000,
		0x3ff0000000000000, 0x8000000000000000, 0x7ff8000000000042} {
		if got := math.Float64bits(math.Float64frombits(word)); got != word {
			t.Fatalf("word=%016x got=%016x", word, got)
		}
	}
	for _, word := range []uint32{0, 1, 0x007fffff, 0x00800000, 0x3f800000, 0x80000000, 0x7fc00042} {
		if got := math.Float32bits(math.Float32frombits(word)); got != word {
			t.Fatalf("word=%08x got=%08x", word, got)
		}
	}
	if math.Float64bits(math.MaxFloat64) != 0x7fefffffffffffff ||
		math.Float32bits(math.MaxFloat32) != 0x7f7fffff ||
		math.Float64bits(math.SmallestNonzeroFloat64) != 1 ||
		math.Float32bits(math.SmallestNonzeroFloat32) != 1 {
		t.Fatal("unexpected representation limit")
	}
}

func TestAdjacentValues(t *testing.T) {
	if math.Nextafter(1, 0) != 1-0x1p-53 || math.Nextafter(1, 2) != 1+0x1p-52 {
		t.Fatal("unexpected spacing around one")
	}
	if math.Nextafter32(1, 0) != 1-0x1p-24 || math.Nextafter32(1, 2) != 1+0x1p-23 {
		t.Fatal("unexpected float32 spacing")
	}
	smallestNormal := math.Float64frombits(0x0010000000000000)
	if smallestNormal-math.Nextafter(smallestNormal, 0) != math.SmallestNonzeroFloat64 {
		t.Fatal("normal/subnormal boundary")
	}
	n := int64(1<<53 + 1)
	if float64(n) != 1<<53 {
		t.Fatal("unexpected integer rounding")
	}
	if !math.IsInf(math.Nextafter(math.MaxFloat64, math.Inf(1)), 1) {
		t.Fatal("next value should be positive infinity")
	}
}

func TestSignedZeroDirections(t *testing.T) {
	neg := math.Copysign(0, -1)
	if math.Signbit(math.Nextafter(0, neg)) || !math.Signbit(math.Nextafter(neg, 0)) {
		t.Fatal("equal zeros must preserve first argument")
	}
	if math.Nextafter(neg, 1) != math.SmallestNonzeroFloat64 ||
		math.Nextafter(0, -1) != -math.SmallestNonzeroFloat64 {
		t.Fatal("sign must follow nonzero direction")
	}
	if math.Float32bits(math.Nextafter32(float32(neg), 0)) != 0x80000000 ||
		math.Nextafter32(float32(neg), 1) != math.SmallestNonzeroFloat32 ||
		math.Nextafter32(0, -1) != -math.SmallestNonzeroFloat32 {
		t.Fatal("float32 zero directions")
	}
	if !math.IsNaN(math.Nextafter(math.NaN(), 1)) ||
		!math.IsNaN(math.Nextafter(1, math.NaN())) {
		t.Fatal("NaN propagation")
	}
}

func TestExponentContracts(t *testing.T) {
	for _, x := range []float64{12, -12, 0.75, math.SmallestNonzeroFloat64, math.MaxFloat64} {
		f, e := math.Frexp(x)
		if math.Abs(f) < 0.5 || math.Abs(f) >= 1 || math.Ldexp(f, e) != x {
			t.Fatal(x, f, e)
		}
	}
	if math.Ilogb(12) != 3 || math.Logb(12) != 3 ||
		math.Ilogb(math.SmallestNonzeroFloat64) != -1074 {
		t.Fatal("exponent convention")
	}
	for _, x := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		if math.Ilogb(x) != math.MaxInt32 {
			t.Fatal("Ilogb sentinel", x)
		}
	}
	if math.Ilogb(0) != math.MinInt32 || !math.IsInf(math.Logb(0), -1) ||
		!math.IsInf(math.Logb(math.Inf(-1)), 1) || !math.IsNaN(math.Logb(math.NaN())) {
		t.Fatal("special exponent results")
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

func TestAdditionalExponentBoundaries(t *testing.T) {
	for _, x := range []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1)} {
		f, e := math.Frexp(x)
		if math.Float64bits(f) != math.Float64bits(x) || e != 0 {
			t.Fatal(x, f, e)
		}
	}
	f, e := math.Frexp(math.NaN())
	if !math.IsNaN(f) || e != 0 || math.Ldexp(1, -1075) != 0 ||
		!math.IsInf(math.Ldexp(1, 1024), 1) {
		t.Fatal(f, e)
	}
	if !math.IsInf(float64(math.Nextafter32(math.MaxFloat32, float32(math.Inf(1)))), 1) {
		t.Fatal("float32 maximum successor")
	}
}
