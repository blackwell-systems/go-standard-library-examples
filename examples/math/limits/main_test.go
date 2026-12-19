package main

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"math/bits"
	"os"
	"strconv"
	"testing"
)

func TestLimits(t *testing.T) {
	w := bits.UintSize
	if w != strconv.IntSize {
		t.Fatal(w)
	}
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(w-1)), big.NewInt(1))
	min := new(big.Int).Neg(new(big.Int).Add(max, big.NewInt(1)))
	if int64(math.MaxInt) != max.Int64() || int64(math.MinInt) != min.Int64() {
		t.Fatal("native signed")
	}
	u := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(w)), big.NewInt(1))
	if uint64(math.MaxUint) != u.Uint64() {
		t.Fatal("native unsigned")
	}
	for _, tc := range []struct {
		w        int
		min, max int64
		umax     uint64
	}{{8, math.MinInt8, math.MaxInt8, math.MaxUint8}, {16, math.MinInt16, math.MaxInt16, math.MaxUint16}, {32, math.MinInt32, math.MaxInt32, math.MaxUint32}, {64, math.MinInt64, math.MaxInt64, math.MaxUint64}} {
		hi := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(tc.w-1)), big.NewInt(1))
		lo := new(big.Int).Neg(new(big.Int).Add(hi, big.NewInt(1)))
		u := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(tc.w)), big.NewInt(1))
		if tc.max != hi.Int64() || tc.min != lo.Int64() || tc.umax != u.Uint64() {
			t.Fatal(tc)
		}
	}
	var signed int8 = math.MaxInt8
	signed++
	var unsigned uint8 = math.MaxUint8
	unsigned++
	if signed != math.MinInt8 || unsigned != 0 {
		t.Fatal(signed, unsigned)
	}
	for _, x := range []int64{-129, -128, -1, 0, 127, 128, 255, 256} {
		ok := x >= math.MinInt8 && x <= math.MaxInt8
		if ok != (int64(int8(x)) == x) {
			t.Fatal(x)
		}
	}
	t.Logf("native bits=%d, signed wrap=%d unsigned wrap=%d, uint8(256 variable)=%d", w, signed, unsigned, uint8(uint64(unsigned)+256))
}
func TestCheckedNarrowing(t *testing.T) {
	for x := int64(-300); x <= 300; x++ {
		s, ok := narrowInt8(x)
		if ok != (int64(int8(x)) == x) || ok && int64(s) != x || !ok && s != 0 {
			t.Fatal(x, s, ok)
		}
		u, ok := narrowUint8(x)
		if ok != (int64(uint8(x)) == x) || ok && int64(u) != x || !ok && u != 0 {
			t.Fatal(x, u, ok)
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
	for k := 1; k <= 7; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
