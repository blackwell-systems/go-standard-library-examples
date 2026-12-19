package main

import (
	"math"
	"strconv"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	for _, v := range []float32{0, math.Float32frombits(1 << 31), 0.1, math.SmallestNonzeroFloat32, math.MaxFloat32} {
		narrow, _ := shortest(v)
		got, err := strconv.ParseFloat(narrow, 32)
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
