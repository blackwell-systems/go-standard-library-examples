package main

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	for _, v := range []float32{0, math.Float32frombits(1 << 31), 0.1, math.SmallestNonzeroFloat32, math.MaxFloat32} {
		got, err := strconv.ParseFloat(shortest(v), 32)
		if err != nil || math.Float32bits(float32(got)) != math.Float32bits(v) {
			t.Fatal(v, got, err)
		}
	}
	for _, v := range []float64{0, math.Copysign(0, -1), 0.1, math.SmallestNonzeroFloat64, math.MaxFloat64} {
		text := string(strconv.AppendFloat(nil, v, 'g', -1, 64))
		got, err := strconv.ParseFloat(text, 64)
		if err != nil || math.Float64bits(got) != math.Float64bits(v) {
			t.Fatal(v, text, got, err)
		}
	}
}

func TestGrammarAndRange(t *testing.T) {
	a, b, err := rounded("16777217")
	if err != nil || a != 16777216 || b != 16777217 {
		t.Fatal(a, b, err)
	}
	if v, err := strconv.ParseFloat("0x1.8p+1", 64); err != nil || v != 3 {
		t.Fatal(v, err)
	}
	if v, err := strconv.ParseFloat("1e1000", 64); !errors.Is(err, strconv.ErrRange) || !math.IsInf(v, 1) {
		t.Fatal(v, err)
	}
	if v, err := strconv.ParseFloat("NaN", 64); err != nil || !math.IsNaN(v) {
		t.Fatal(v, err)
	}
	if v, err := strconv.ParseFloat("-Inf", 64); err != nil || !math.IsInf(v, -1) {
		t.Fatal(v, err)
	}
	if _, err := strconv.ParseFloat(" 1", 64); !errors.Is(err, strconv.ErrSyntax) {
		t.Fatal(err)
	}
	if v, err := complexText("1.25-2.5i"); err != nil || v != "(1.25-2.5i)" {
		t.Fatal(v, err)
	}
}
