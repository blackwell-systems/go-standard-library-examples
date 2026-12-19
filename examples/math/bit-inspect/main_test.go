package main

import (
	"bytes"
	"errors"
	"math/bits"
	"os"
	"testing"
)

func inspect(x uint64, w int) (length, leading, trailing, ones int, reversed uint64) {
	trailing = w
	for i := 0; i < w; i++ {
		if x&(uint64(1)<<i) != 0 {
			if trailing == w {
				trailing = i
			}
			length = i + 1
			ones++
			reversed |= uint64(1) << (w - 1 - i)
		}
	}
	return length, w - length, trailing, ones, reversed
}
func rotate(x uint64, w, k int) uint64 {
	var out uint64
	for i := 0; i < w; i++ {
		if x&(uint64(1)<<i) != 0 {
			j := (i + k%w + w) % w
			out |= uint64(1) << j
		}
	}
	return out
}
func reverseBytes(x uint64, w int) uint64 {
	var out uint64
	for i := 0; i < w/8; i++ {
		out |= ((x >> uint(8*i)) & 255) << uint(w-8-8*i)
	}
	return out
}
func TestByteExhaustive(t *testing.T) {
	for x := 0; x < 256; x++ {
		u := uint8(x)
		l, z, r, o, v := inspect(uint64(u), 8)
		if bits.Len8(u) != l || bits.LeadingZeros8(u) != z || bits.TrailingZeros8(u) != r || bits.OnesCount8(u) != o || uint64(bits.Reverse8(u)) != v {
			t.Fatal(x)
		}
		for k := -17; k <= 17; k++ {
			if uint64(bits.RotateLeft8(u, k)) != rotate(uint64(u), 8, k) {
				t.Fatal(x, k)
			}
		}
	}
	t.Log("256 byte vectors, 8960 rotations")
}
func values(w int) []uint64 {
	mask := ^uint64(0)
	if w < 64 {
		mask = (uint64(1) << w) - 1
	}
	xs := []uint64{0, 1, 2, 3, 7, mask, mask - 1, mask / 2, mask/2 + 1, 0xaaaaaaaaaaaaaaaa & mask, 0x5555555555555555 & mask, 0x0123456789abcdef & mask}
	for i := 0; i < w; i++ {
		p := uint64(1) << i
		xs = append(xs, p, p-1, p+1)
	}
	seen := map[uint64]bool{}
	out := []uint64{}
	for _, x := range xs {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}
func TestWideInspection(t *testing.T) {
	for _, native := range []bool{false, true} {
		w := 64
		if native {
			w = bits.UintSize
		}
		xs := values(w)
		count := 0
		for _, x := range xs {
			l, z, r, o, v := inspect(x, w)
			if !native {
				if bits.Len64(x) != l || bits.LeadingZeros64(x) != z || bits.TrailingZeros64(x) != r || bits.OnesCount64(x) != o || bits.Reverse64(x) != v || bits.ReverseBytes64(x) != reverseBytes(x, w) {
					t.Fatal(x)
				}
			}
			if native {
				u := uint(x)
				if bits.Len(u) != l || bits.LeadingZeros(u) != z || bits.TrailingZeros(u) != r || bits.OnesCount(u) != o || uint64(bits.Reverse(u)) != v || uint64(bits.ReverseBytes(u)) != reverseBytes(x, w) {
					t.Fatal(x)
				}
			}
			for _, k := range []int{-129, -65, -64, -63, -1, 0, 1, 31, 32, 63, 64, 65, 129} {
				want := rotate(x, w, k)
				if !native && bits.RotateLeft64(x, k) != want {
					t.Fatal(x, k)
				}
				if native && uint64(bits.RotateLeft(uint(x), k)) != want {
					t.Fatal(x, k)
				}
				count++
			}
		}
		t.Logf("width=%d, vectors=%d rotations=%d", w, len(xs), count)
	}
	for _, x := range values(32) {
		if uint64(bits.ReverseBytes32(uint32(x))) != reverseBytes(x, 32) {
			t.Fatal(x)
		}
	}
}
func TestFirstSet(t *testing.T) {
	if i, ok := firstSet(0); i != 0 || ok {
		t.Fatal(i, ok)
	}
	for _, x := range values(64) {
		if x != 0 {
			_, _, want, _, _ := inspect(x, 64)
			i, ok := firstSet(x)
			if !ok || i != want {
				t.Fatal(x, i, ok, want)
			}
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
	for k := 1; k <= 6; k++ {
		w := &failingWriter{failAt: k, err: sentinel}
		if err := run(w); !errors.Is(err, sentinel) || w.calls != k {
			t.Fatal(k, w.calls, err)
		}
	}
}
