package main

import (
	"bytes"
	"math"
	"os"
	"testing"
)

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

func TestFloatToInt64(t *testing.T) {
	for _, tc := range []struct {
		x    float64
		want int64
		ok   bool
	}{
		{0, 0, true}, {math.Copysign(0, -1), 0, true}, {-3, -3, true},
		{1 << 53, 1 << 53, true}, {-0x1p63, math.MinInt64, true},
		{math.Nextafter(0x1p63, 0), math.MaxInt64 - 1023, true},
		{math.Nextafter(-0x1p63, math.Inf(-1)), 0, false},
		{0x1p63, 0, false}, {0.5, 0, false}, {1e300, 0, false},
		{math.Inf(1), 0, false}, {math.Inf(-1), 0, false}, {math.NaN(), 0, false},
	} {
		if got, ok := floatToInt64(tc.x); got != tc.want || ok != tc.ok {
			t.Errorf("floatToInt64(%g) = %d, %t", tc.x, got, ok)
		}
	}
}
