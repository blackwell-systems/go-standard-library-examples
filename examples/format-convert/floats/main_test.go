package main

import (
	"errors"
	"math"
	"strconv"
	"testing"
)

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
}
