package main

import (
	"bytes"
	"errors"
	"math/big"
	"os"
	"testing"
)

func TestSignedBitwise(t *testing.T) {
	for x := int64(-64); x <= 64; x++ {
		for y := int64(-64); y <= 64; y++ {
			a, b := big.NewInt(x), big.NewInt(y)
			for _, tc := range []struct {
				got  *big.Int
				want int64
			}{
				{new(big.Int).And(a, b), x & y}, {new(big.Int).AndNot(a, b), x &^ y}, {new(big.Int).Or(a, b), x | y}, {new(big.Int).Xor(a, b), x ^ y},
			} {
				if tc.got.Int64() != tc.want {
					t.Fatal(x, y, tc)
				}
			}
		}
		a := big.NewInt(x)
		if new(big.Int).Not(a).Int64() != ^x {
			t.Fatal(x)
		}
		for k := uint(0); k <= 12; k++ {
			if new(big.Int).Lsh(a, k).Int64() != x<<k || new(big.Int).Rsh(a, k).Int64() != x>>k || a.Bit(int(k)) != uint((x>>k)&1) {
				t.Fatal(x, k)
			}
			for b := uint(0); b <= 1; b++ {
				want := (x &^ (int64(1) << k)) | (int64(b) << k)
				if new(big.Int).SetBit(a, int(k), b).Int64() != want {
					t.Fatal(x, k, b)
				}
			}
		}
	}
}
func TestMagnitudeAndWords(t *testing.T) {
	for n := int64(-1024); n <= 1024; n++ {
		a := big.NewInt(n)
		mag := n
		if mag < 0 {
			mag = -mag
		}
		length := 0
		for v := mag; v != 0; v >>= 1 {
			length++
		}
		trailing := uint(0)
		if mag != 0 {
			for v := mag; v&1 == 0; v >>= 1 {
				trailing++
			}
		}
		if a.BitLen() != length || a.TrailingZeroBits() != trailing || new(big.Int).SetBytes(a.Bytes()).Int64() != mag {
			t.Fatal(n)
		}
		buf := []byte{255, 255, 255, 255}
		got := a.FillBytes(buf)
		want := []byte{0, 0, byte(mag >> 8), byte(mag)}
		if !bytes.Equal(got, want) || !bytes.Equal(buf, want) {
			t.Fatal(n, got)
		}
	}
	words := []big.Word{5, 1}
	x := new(big.Int).SetBits(words)
	saved := new(big.Int).Set(x)
	words[0] = 7
	if x.Cmp(new(big.Int).Add(saved, big.NewInt(2))) != 0 {
		t.Fatal(x, saved)
	}
	x.Bits()[0] = 9
	if words[0] != 9 {
		t.Fatal(words)
	}
	// Mutate returned bytes, not borrowed words, to show independent ownership.
	copyBytes := x.Bytes()
	copyBytes[len(copyBytes)-1] = 0
	if x.Bits()[0] != 9 || saved.Bits()[0] != 5 {
		t.Fatal(x, saved)
	}
}
func TestBitPanics(t *testing.T) {
	for _, op := range []func(){func() { big.NewInt(258).FillBytes(make([]byte, 1)) }, func() { big.NewInt(1).Bit(-1) }, func() { new(big.Int).SetBit(big.NewInt(1), 0, 2) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			op()
		}()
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
	if w.calls == w.failAt {
		return 0, w.err
	}
	return len(p), nil
}
func TestWriteErrors(t *testing.T) {
	sentinel := errors.New("injected writer failure")
	for k := 1; k <= 4; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
