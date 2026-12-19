package main

import (
	"bytes"
	"compress/lzw"
	"errors"
	"io"
	"os"
	"testing"
)

func pack(dst io.Writer, input []byte, order lzw.Order, width int) error {
	w := lzw.NewWriter(dst, order, width)
	_, err := w.Write(input)
	return errors.Join(err, w.Close())
}

func TestIndependentPacking(t *testing.T) {
	// width 2: clear=4, literal=2, EOF=5; three bits per code.
	// LSB: 4 | 2<<3 | 5<<6 = 0x154; MSB: 100 010 101.
	for _, tc := range []struct {
		order lzw.Order
		wire  []byte
	}{{lzw.LSB, []byte{0x54, 0x01}}, {lzw.MSB, []byte{0x8a, 0x80}}} {
		got, err := unpack(bytes.NewReader(tc.wire), tc.order, 2)
		if err != nil || !bytes.Equal(got, []byte{2}) {
			t.Fatal(got, err)
		}
		var b bytes.Buffer
		if err := pack(&b, []byte{2}, tc.order, 2); err != nil || !bytes.Equal(b.Bytes(), tc.wire) {
			t.Fatal(b.Bytes(), err)
		}
	}
}

func TestIndependentDictionaryGrowth(t *testing.T) {
	// width 3: clear=8, EOF=9; first new code=10 for [0,1].
	// Codes 8,0,1,10,10,9 are all four bits in this short sequence.
	input := []byte{0, 1, 0, 1, 0, 1}
	for _, tc := range []struct {
		order lzw.Order
		wire  []byte
	}{{lzw.LSB, []byte{0x08, 0xa1, 0x9a}}, {lzw.MSB, []byte{0x80, 0x1a, 0xa9}}} {
		got, err := unpack(bytes.NewReader(tc.wire), tc.order, 3)
		if err != nil || !bytes.Equal(got, input) {
			t.Fatal(got, err)
		}
		var b bytes.Buffer
		if err := pack(&b, input, tc.order, 3); err != nil || !bytes.Equal(b.Bytes(), tc.wire) {
			t.Fatal(b.Bytes(), err)
		}
	}
}

func TestParameters(t *testing.T) {
	for _, tc := range []struct {
		order lzw.Order
		width int
	}{{lzw.Order(7), 8}, {lzw.LSB, 1}, {lzw.MSB, 9}} {
		var b bytes.Buffer
		w := lzw.NewWriter(&b, tc.order, tc.width)
		if n, err := w.Write([]byte{0}); n != 0 || err == nil || b.Len() != 0 {
			t.Fatal(n, err, b.Len())
		}
		if _, err := unpack(bytes.NewReader(nil), tc.order, tc.width); err == nil {
			t.Fatal("invalid reader parameters accepted")
		}
	}
	var b bytes.Buffer
	w := lzw.NewWriter(&b, lzw.LSB, 2)
	if n, err := w.Write([]byte{4}); n != 0 || err == nil {
		t.Fatal(n, err)
	}
	if err := w.Close(); err == nil {
		t.Fatal("lost write error")
	}
}

func TestMismatchedParameters(t *testing.T) {
	// A mismatched bit order can coincidentally reconstruct the same bytes.
	got, err := unpack(bytes.NewReader([]byte{0x54, 0x01}), lzw.MSB, 2)
	if err != nil || !bytes.Equal(got, []byte{2}) {
		t.Fatal(got, err)
	}
	// This longer original vector distinguishes the mismatched settings.
	wire := []byte{0x08, 0xa1, 0x9a}
	input := []byte{0, 1, 0, 1, 0, 1}
	for _, tc := range []struct {
		order lzw.Order
		width int
	}{{lzw.MSB, 3}, {lzw.LSB, 2}} {
		got, err := unpack(bytes.NewReader(wire), tc.order, tc.width)
		if err == nil && bytes.Equal(got, input) {
			t.Fatal("unexpected matching reconstruction", tc)
		}
	}
}

func TestWidthsAndEmpty(t *testing.T) {
	for _, order := range []lzw.Order{lzw.LSB, lzw.MSB} {
		for width := 2; width <= 8; width++ {
			for _, input := range [][]byte{nil, bytes.Repeat([]byte{0, 1, byte(1<<width - 1)}, 80)} {
				var b bytes.Buffer
				if err := pack(&b, input, order, width); err != nil {
					t.Fatal(err)
				}
				got, err := unpack(&b, order, width)
				if err != nil || !bytes.Equal(got, input) {
					t.Fatal(order, width, len(got), err)
				}
			}
		}
	}
}

func TestTruncatedEndCode(t *testing.T) {
	got, err := unpack(bytes.NewReader([]byte{0x54}), lzw.LSB, 2)
	if !bytes.Equal(got, []byte{2}) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(got, err)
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
