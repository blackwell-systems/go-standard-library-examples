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

func TestNearExceptionalValues(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, tc := range []struct {
		got, want float64
		ok        bool
	}{
		{inf, inf, true}, {-inf, inf, false}, {inf, 1, false}, {1, inf, false},
		{nan, nan, false}, {nan, inf, false}, {1, nan, false},
		{math.MaxFloat64, -math.MaxFloat64, false},
		{1, 1, true}, {1 + 0x1p-40, 1, true}, {1.1, 1, false},
	} {
		if got := near(tc.got, tc.want, 1e-9, 1e-9); got != tc.ok {
			t.Errorf("near(%g, %g) = %t", tc.got, tc.want, got)
		}
	}
}
