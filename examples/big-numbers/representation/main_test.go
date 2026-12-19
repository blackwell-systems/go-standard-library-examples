package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"
)

func TestIntText(t *testing.T) {
	for _, tc := range []struct {
		s    string
		base int
		want int64
	}{
		{"0x1_00", 0, 256}, {"0b101", 0, 5}, {"077", 0, 63}, {"0o77", 0, 63},
		{"-100", 16, -256}, {"Z", 62, 61}, {"Z", 36, 35},
	} {
		v, ok := new(big.Int).SetString(tc.s, tc.base)
		if !ok || v.Int64() != tc.want {
			t.Fatal(tc, v, ok)
		}
	}
	for _, tc := range []struct {
		s string
		b int
	}{{"12junk", 10}, {"1_0", 10}, {"1__0", 0}, {"0x", 0}} {
		if v, ok := new(big.Int).SetString(tc.s, tc.b); ok || v != nil {
			t.Fatal(tc)
		}
	}
	for i := int64(-64); i <= 64; i++ {
		v := big.NewInt(i)
		for b := 2; b <= big.MaxBase; b++ {
			prefix := []byte("n=")
			out := v.Append(prefix, b)
			if string(out[:2]) != "n=" || string(out[2:]) != v.Text(b) {
				t.Fatal(i, b)
			}
			n, ok := new(big.Int).SetString(string(out[2:]), b)
			if !ok || n.Cmp(v) != 0 {
				t.Fatal(i, b, n)
			}
		}
		data, err := v.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		var z big.Int
		if err := z.UnmarshalText(data); err != nil || z.Cmp(v) != 0 {
			t.Fatal(i, err)
		}
	}
	if fmt.Sprintf("%#x", big.NewInt(256)) != "0x100" {
		t.Fatal("format")
	}
	var v big.Int
	if n, err := fmt.Fscan(strings.NewReader("-123"), &v); n != 1 || err != nil || v.Int64() != -123 {
		t.Fatal(n, err, &v)
	}
	if err := v.UnmarshalText([]byte("bad")); err == nil {
		t.Fatal("invalid integer")
	}
}
func TestRatText(t *testing.T) {
	for d := int64(1); d <= 17; d++ {
		for n := int64(-17); n <= 17; n++ {
			v := big.NewRat(n, d)
			data, err := v.MarshalText()
			if err != nil {
				t.Fatal(err)
			}
			var z big.Rat
			if err := z.UnmarshalText(data); err != nil || z.Cmp(v) != 0 {
				t.Fatal(n, d, err)
			}
			var s big.Rat
			if c, err := fmt.Fscan(strings.NewReader(v.String()), &s); c != 1 || err != nil || s.Cmp(v) != 0 {
				t.Fatal(n, d, c, err)
			}
		}
	}
	v, ok := new(big.Rat).SetString("0.125")
	if !ok || v.Cmp(big.NewRat(1, 8)) != 0 {
		t.Fatal(v)
	}
	if _, ok := new(big.Rat).SetString("1/0"); ok {
		t.Fatal("zero denominator")
	}
	if err := new(big.Rat).UnmarshalText([]byte("1/0")); err == nil {
		t.Fatal("zero denominator")
	}
}
func TestFloatText(t *testing.T) {
	// Binary exponent spelling preserves the stored dyadic value.
	// Shortest decimal text has a separate bounded discrepancy probe.
	for p := uint(3); p <= 12; p++ {
		for n := int64(-31); n <= 31; n++ {
			v := new(big.Float).SetPrec(p).SetRat(big.NewRat(n, 8))
			data := []byte(v.Text('b', 0))
			z := new(big.Float).SetPrec(p)
			if err := z.UnmarshalText(data); err != nil || z.Cmp(v) != 0 {
				t.Fatal(p, n, string(data), err)
			}
			text, err := v.MarshalText()
			if err != nil || string(text) != v.Text('g', -1) {
				t.Fatal(p, n, err)
			}
			if string(v.Append([]byte("v="), 'g', -1)) != "v="+v.Text('g', -1) {
				t.Fatal(p, n)
			}
		}
	}
	var v big.Float
	if n, err := fmt.Fscan(strings.NewReader("1.25"), &v); n != 1 || err != nil || v.Cmp(big.NewFloat(1.25)) != 0 {
		t.Fatal(n, err)
	}
	if fmt.Sprintf("%.2f", &v) != "1.25" || v.String() != "1.25" {
		t.Fatal(&v)
	}
	if err := v.UnmarshalText([]byte("1.25junk")); err == nil {
		t.Fatal("trailing input")
	}
}
func TestJSON(t *testing.T) {
	n := new(big.Int).Lsh(big.NewInt(1), 100)
	n.Add(n, big.NewInt(1))
	for _, v := range []*big.Int{n, new(big.Int).Neg(n), big.NewInt(0)} {
		data, err := json.Marshal(v)
		if err != nil || string(data) != v.String() {
			t.Fatal(err, string(data))
		}
		var z big.Int
		if err := json.Unmarshal(data, &z); err != nil || z.Cmp(v) != 0 {
			t.Fatal(err, &z)
		}
		raw, err := v.MarshalJSON()
		if err != nil || !bytes.Equal(raw, data) {
			t.Fatal(err)
		}
		if err := z.UnmarshalJSON([]byte("null")); err != nil || z.Cmp(v) != 0 {
			t.Fatal(err, &z)
		}
		if err := json.Unmarshal([]byte("null"), &z); err != nil || z.Cmp(v) != 0 {
			t.Fatal(err, &z)
		}
	}
	var ptr *big.Int
	if err := json.Unmarshal([]byte("123"), &ptr); err != nil || ptr.Int64() != 123 {
		t.Fatal(err, ptr)
	}
	if err := json.Unmarshal([]byte("null"), &ptr); err != nil || ptr != nil {
		t.Fatal(err, ptr)
	}
	if err := json.Unmarshal([]byte(`"123"`), new(big.Int)); err == nil {
		t.Fatal("quoted int")
	}
	if err := json.Unmarshal([]byte("1.25"), new(big.Int)); err == nil {
		t.Fatal("fraction")
	}
}
func TestGobRoundTrip(t *testing.T) {
	for n := int64(-31); n <= 31; n++ {
		i := big.NewInt(n)
		raw, err := i.GobEncode()
		if err != nil {
			t.Fatal(err)
		}
		var j big.Int
		if err := j.GobDecode(raw); err != nil || i.Cmp(&j) != 0 {
			t.Fatal(n, err)
		}
		r := big.NewRat(n, 17)
		raw, err = r.GobEncode()
		if err != nil {
			t.Fatal(err)
		}
		var s big.Rat
		if err := s.GobDecode(raw); err != nil || r.Cmp(&s) != 0 {
			t.Fatal(n, err)
		}
		for m := big.ToNearestEven; m <= big.ToPositiveInf; m++ {
			x := new(big.Float).SetPrec(7).SetMode(m).SetRat(r)
			raw, err = x.GobEncode()
			if err != nil {
				t.Fatal(err)
			}
			var y big.Float
			if err := y.GobDecode(raw); err != nil || x.Cmp(&y) != 0 || x.Prec() != y.Prec() || x.Mode() != y.Mode() || x.Acc() != y.Acc() || x.Signbit() != y.Signbit() {
				t.Fatal(n, m, err)
			}
			z := new(big.Float).SetPrec(3).SetMode(big.ToNegativeInf)
			want := new(big.Float).SetPrec(3).SetMode(big.ToNegativeInf).Set(x)
			if err := z.GobDecode(raw); err != nil || z.Cmp(want) != 0 || z.Prec() != want.Prec() || z.Mode() != want.Mode() || z.Acc() != want.Acc() {
				t.Fatal(n, m, err, z, want)
			}
		}
	}
	// Stream envelope, not just the standalone GobEncode payload.
	var b bytes.Buffer
	x := new(big.Float).SetPrec(3).SetMode(big.ToNearestAway).SetRat(big.NewRat(21, 16))
	if err := gob.NewEncoder(&b).Encode(x); err != nil {
		t.Fatal(err)
	}
	var z big.Float
	if err := gob.NewDecoder(&b).Decode(&z); err != nil || z.Cmp(x) != 0 || z.Prec() != x.Prec() || z.Mode() != x.Mode() || z.Acc() != x.Acc() {
		t.Fatal(err)
	}
}
func TestGobErrors(t *testing.T) {
	// Isolated fresh receivers. No rollback guarantee after invalid input.
	for _, f := range []func([]byte) error{new(big.Int).GobDecode, new(big.Rat).GobDecode, new(big.Float).GobDecode} {
		if err := f([]byte{255, 0, 0, 0, 0, 0}); err == nil {
			t.Fatal("version")
		}
	}
	if err := new(big.Rat).GobDecode([]byte{2, 0, 0, 0, 5, 1}); err == nil {
		t.Fatal("short numerator")
	}
	if err := new(big.Float).GobDecode([]byte{1, 2, 0, 0, 0, 3}); err == nil {
		t.Fatal("short finite")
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
	if w.calls >= w.failAt {
		return 0, w.err
	}
	return len(p), nil
}
func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected failure")
	for k := 1; k <= 10; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, err, w.calls)
		}
	}
}
