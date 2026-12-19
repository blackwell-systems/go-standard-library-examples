package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"testing"
)

func TestRoundingPolicies(t *testing.T) {
	for _, tc := range []struct {
		x    float64
		want [5]float64
	}{
		{-3.5, [5]float64{-4, -3, -3, -4, -4}},
		{-2.5, [5]float64{-3, -2, -2, -3, -2}},
		{2.5, [5]float64{2, 3, 2, 3, 2}},
		{3.5, [5]float64{3, 4, 3, 4, 4}},
	} {
		x := tc.x
		got := [5]float64{math.Floor(x), math.Ceil(x), math.Trunc(x), math.Round(x), math.RoundToEven(x)}
		if got != tc.want {
			t.Fatal(x, got, tc.want)
		}
	}
}

func TestHalfwayNeighbors(t *testing.T) {
	for i, x := range []float64{math.Nextafter(0.5, 0), 0.5, math.Nextafter(0.5, 1)} {
		away := []float64{0, 1, 1}[i]
		even := []float64{0, 0, 1}[i]
		for _, sign := range []float64{1, -1} {
			v := math.Copysign(x, sign)
			if math.Float64bits(math.Round(v)) != math.Float64bits(math.Copysign(away, sign)) ||
				math.Float64bits(math.RoundToEven(v)) != math.Float64bits(math.Copysign(even, sign)) {
				t.Fatal(i, sign)
			}
		}
	}
}

func TestRoundingSpecialValues(t *testing.T) {
	for _, f := range []func(float64) float64{math.Floor, math.Ceil, math.Trunc, math.Round, math.RoundToEven} {
		for _, x := range []float64{0, math.Copysign(0, -1), math.Inf(1), math.Inf(-1)} {
			if math.Float64bits(f(x)) != math.Float64bits(x) {
				t.Fatal(x, f(x))
			}
		}
		if !math.IsNaN(f(math.NaN())) {
			t.Fatal("NaN")
		}
	}
}

func TestDecomposition(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, tc := range []struct{ x, i, f float64 }{
		{-2, -2, neg}, {-0.25, neg, -0.25}, {neg, neg, neg},
		{2.75, 2, 0.75}, {0, 0, 0},
	} {
		i, f := math.Modf(tc.x)
		if math.Float64bits(i) != math.Float64bits(tc.i) ||
			math.Float64bits(f) != math.Float64bits(tc.f) || i+f != tc.x {
			t.Fatal(tc, i, f)
		}
	}
	for _, x := range []float64{math.Inf(1), math.Inf(-1)} {
		i, f := math.Modf(x)
		if i != x || !math.IsNaN(f) {
			t.Fatal(x, i, f)
		}
	}
	i, f := math.Modf(math.NaN())
	if !math.IsNaN(i) || !math.IsNaN(f) {
		t.Fatal(i, f)
	}
}

func TestRemainderPolicies(t *testing.T) {
	for x := int64(-20); x <= 20; x++ {
		for y := int64(-8); y <= 8; y++ {
			if y == 0 {
				continue
			}
			q, r := x/y, x%y
			abs := func(v int64) int64 {
				if v < 0 {
					return -v
				}
				return v
			}
			nearest := q
			if 2*abs(r) > abs(y) || 2*abs(r) == abs(y) && q%2 != 0 {
				if (x < 0) == (y < 0) {
					nearest++
				} else {
					nearest--
				}
			}
			if math.Mod(float64(x), float64(y)) != float64(r) ||
				math.Remainder(float64(x), float64(y)) != float64(x-nearest*y) {
				t.Fatal(x, y, q, r, nearest)
			}
		}
	}
}

func TestRoundedQuotientCounterexample(t *testing.T) {
	const x, y = int64(1 << 53), int64(3)
	q, r := x/y, x%y
	if r != 2 || x-(q+1)*y != -1 {
		t.Fatal(q, r)
	}
	a, b := float64(x), float64(y)
	if math.RoundToEven(a/b) != float64(q) || a-float64(math.RoundToEven(a/b)*b) != 2 ||
		math.Mod(a, b) != 2 || math.Remainder(a, b) != -1 {
		t.Fatal("false halfway quotient")
	}
	d := math.SmallestNonzeroFloat64
	if !math.IsInf(1/d, 1) || math.Mod(1, d) != 0 || math.Remainder(1, d) != 0 {
		t.Fatal("overflowing intermediate quotient")
	}
}

func TestRemainderSpecialValues(t *testing.T) {
	neg := math.Copysign(0, -1)
	for _, f := range []func(float64, float64) float64{math.Mod, math.Remainder} {
		for _, pair := range [][2]float64{{1, 0}, {math.Inf(1), 3}, {math.NaN(), 3}, {3, math.NaN()}} {
			if !math.IsNaN(f(pair[0], pair[1])) {
				t.Fatal(pair)
			}
		}
		for _, y := range []float64{math.Inf(1), math.Inf(-1)} {
			if f(-3, y) != -3 {
				t.Fatal(y)
			}
		}
		if !math.Signbit(f(neg, 3)) || !math.Signbit(f(-6, 3)) {
			t.Fatal("negative zero remainder")
		}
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
	for k := 1; k <= 5; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
