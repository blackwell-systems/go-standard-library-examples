package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"os"
	"testing"
)

func TestUnsigned(t *testing.T) {
	for _, tc := range []struct {
		value uint64
		want  []byte
	}{
		{0, []byte{0}},
		{127, []byte{0x7F}},
		{128, []byte{0x80, 1}},
		{300, []byte{0xAC, 2}},
		{math.MaxUint16, []byte{0xFF, 0xFF, 3}},
		{math.MaxUint32, []byte{0xFF, 0xFF, 0xFF, 0xFF, 15}},
		{math.MaxUint64, append(bytes.Repeat([]byte{0xFF}, 9), 1)},
	} {
		var buf [binary.MaxVarintLen64]byte
		n := binary.PutUvarint(buf[:], tc.value)
		if !bytes.Equal(buf[:n], tc.want) {
			t.Fatal(tc.value, buf[:n])
		}
		v, used := binary.Uvarint(append(buf[:n:n], 0xA5))
		if v != tc.value || used != n {
			t.Fatal(v, used)
		}
	}
	if binary.MaxVarintLen16 != 3 || binary.MaxVarintLen32 != 5 ||
		binary.MaxVarintLen64 != 10 {
		t.Fatal("unexpected maximum lengths")
	}
}

func TestSigned(t *testing.T) {
	for _, tc := range []struct {
		value int64
		wire  uint64
	}{
		{0, 0}, {-1, 1}, {1, 2}, {-2, 3}, {2, 4},
		{math.MinInt64, math.MaxUint64},
		{math.MaxInt64, math.MaxUint64 - 1},
	} {
		var b [binary.MaxVarintLen64]byte
		n := binary.PutVarint(b[:], tc.value)
		u, un := binary.Uvarint(b[:n])
		v, vn := binary.Varint(b[:n])
		if u != tc.wire || v != tc.value || un != n || vn != n {
			t.Fatal(tc, u, v, un, vn)
		}
	}
}

func TestPinnedMalformedLengths(t *testing.T) {
	ten := bytes.Repeat([]byte{0x80}, 10)
	for _, tc := range []struct {
		raw  []byte
		want int
	}{
		{nil, 0}, {[]byte{0x80}, 0}, {ten, 0},
		{append(append([]byte(nil), ten...), 0), -11},
		{append(bytes.Repeat([]byte{0x80}, 9), 2), -10},
	} {
		if v, n := binary.Uvarint(tc.raw); v != 0 || n != tc.want {
			t.Fatal(tc, v, n)
		}
		if v, n := binary.Varint(tc.raw); v != 0 || n != tc.want {
			t.Fatal(tc, v, n)
		}
	}
	if v, n := binary.Uvarint([]byte{0x80, 0}); v != 0 || n != 2 {
		t.Fatal("overlong zero", v, n)
	}
}

func TestReadBoundaries(t *testing.T) {
	for _, tc := range []struct {
		raw  []byte
		want error
	}{
		{nil, io.EOF}, {[]byte{0x80}, io.ErrUnexpectedEOF},
	} {
		if _, err := binary.ReadUvarint(bytes.NewReader(tc.raw)); !errors.Is(err, tc.want) {
			t.Fatal(err)
		}
		if _, err := binary.ReadVarint(bytes.NewReader(tc.raw)); !errors.Is(err, tc.want) {
			t.Fatal(err)
		}
	}
	r := bytes.NewReader(append(bytes.Repeat([]byte{0x80}, 10), 0xA5))
	if _, err := binary.ReadUvarint(r); err == nil {
		t.Fatal("expected overflow")
	}
	if r.Len() != 1 {
		t.Fatal("following byte consumed")
	}
}

func TestPrefixAndFollowingField(t *testing.T) {
	for _, capacity := range []int{1, 16} {
		prefix := make([]byte, 1, capacity)
		prefix[0] = 0xA5
		got := fields(prefix, 300, -2)
		if !bytes.Equal(got, []byte{0xA5, 0xAC, 2, 3}) ||
			len(prefix) != 1 || prefix[0] != 0xA5 {
			t.Fatal(got, prefix)
		}
		r := bytes.NewReader(append(got[1:], 0xFF))
		count, delta, err := readFields(r)
		next, nextErr := r.ReadByte()
		if err != nil || nextErr != nil || count != 300 ||
			delta != -2 || next != 0xFF {
			t.Fatal(count, delta, next, err, nextErr)
		}
	}
}

func TestShortPutPanics(t *testing.T) {
	for _, put := range []func(){
		func() { binary.PutUvarint(make([]byte, 1), 128) },
		func() { binary.PutVarint(make([]byte, 1), -65) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected short buffer panic")
				}
			}()
			put()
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
