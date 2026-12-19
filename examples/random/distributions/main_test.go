package main

import (
	"bytes"
	"errors"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestMoments(t *testing.T) {
	// Wide, preregistered sanity bounds; not a test of generator quality.
	const n = 20000
	for _, tc := range []struct {
		name                     string
		draw                     func() float64
		minMean, maxMean         float64
		minVariance, maxVariance float64
	}{
		{"normal", rand.New(rand.NewPCG(7, 11)).NormFloat64, -0.06, 0.06, 0.9, 1.1},
		{"exponential", rand.New(rand.NewPCG(7, 11)).ExpFloat64, 0.9, 1.1, 0.8, 1.2},
	} {
		var sum, squares float64
		for i := 0; i < n; i++ {
			x := tc.draw()
			if math.IsNaN(x) || math.IsInf(x, 0) || tc.name == "exponential" && x < 0 {
				t.Fatal(tc.name, i, x)
			}
			sum += x
			squares += x * x
		}
		mean := sum / n
		variance := squares/n - mean*mean
		if mean < tc.minMean || mean > tc.maxMean || variance < tc.minVariance || variance > tc.maxVariance {
			t.Fatal(tc.name, mean, variance)
		}
	}
}

func TestZipfSupport(t *testing.T) {
	for bound := uint64(0); bound < 5; bound++ {
		z := rand.NewZipf(rand.New(rand.NewPCG(7, 11)), 2, 1, bound)
		if z == nil {
			t.Fatal(bound)
		}
		for i := 0; i < 2048; i++ {
			if k := z.Uint64(); k > bound {
				t.Fatal(bound, k)
			}
		}
	}
	for _, args := range [][2]float64{{1, 1}, {0.5, 1}, {2, 0.5}} {
		if rand.NewZipf(rand.New(rand.NewPCG(7, 11)), args[0], args[1], 3) != nil {
			t.Fatal(args)
		}
	}
}

func TestZipfWeights(t *testing.T) {
	const n = 20000
	z := rand.NewZipf(rand.New(rand.NewPCG(7, 11)), 2, 1, 3)
	var counts [4]int
	for i := 0; i < n; i++ {
		k := z.Uint64()
		if k > 3 {
			t.Fatal(k)
		}
		counts[k]++
	}
	for i, weight := range []int{144, 36, 16, 9} {
		if math.Abs(float64(counts[i])/n-float64(weight)/205) > 0.03 {
			t.Fatal(i, counts)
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
		t.Fatalf("got %q want %q", b.Bytes(), want)
	}
}

type failingWriter struct {
	calls, failAt int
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
	sentinel := errors.New("injected failure")
	for k := 1; k <= 4; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
