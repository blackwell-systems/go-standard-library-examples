package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"os"
	"testing"
)

func TestRefresher(t *testing.T) {
	const digits = "0123456789abcdef"
	for n := 0; n < 16; n++ {
		got := spell([]byte{byte(n)})
		if got != "0"+digits[n:n+1] {
			t.Fatal(n, got)
		}
	}
	for _, tc := range []struct {
		raw  []byte
		text string
	}{
		{[]byte{0xB6}, "b6"},
		{[]byte{0x41}, "41"},
		{[]byte{0x2F}, "2f"},
		{[]byte{0, 0x7F, 0x80, 0xFF}, "007f80ff"},
		{[]byte{0xDE, 0xAD, 0xBE, 0xEF}, "deadbeef"},
	} {
		if spell(tc.raw) != tc.text ||
			hex.EncodedLen(len(tc.raw)) != len(tc.text) ||
			hex.DecodedLen(len(tc.text)) != len(tc.raw) {
			t.Fatal(tc)
		}
	}
	a, value := byte('A'), byte(0x2F)
	if a != 0x41 || a&0b01000001 != 0x41 ||
		value != 0b00101111 || int(value) != 47 {
		t.Fatal("refresher arithmetic")
	}
}

func TestBufferAndAppend(t *testing.T) {
	raw := []byte{0, 0xAB, 0xFF}
	dst := make([]byte, hex.EncodedLen(len(raw)))
	if n := hex.Encode(dst, raw); n != len(dst) ||
		string(dst) != "00abff" {
		t.Fatal(n, dst)
	}
	decoded := make([]byte, hex.DecodedLen(len(dst)))
	n, err := hex.Decode(decoded, []byte("00AbFF"))
	if err != nil || n != len(raw) || !bytes.Equal(decoded, raw) {
		t.Fatal(n, err, decoded)
	}
	for _, capacity := range []int{1, 16} {
		prefix := make([]byte, 1, capacity)
		prefix[0] = '!'
		out := hex.AppendEncode(prefix, raw)
		if string(out) != "!00abff" || string(prefix) != "!" {
			t.Fatal(out, prefix)
		}
		out, err := decodeField(prefix, "00AbFF")
		if err != nil || !bytes.Equal(out, append([]byte{'!'}, raw...)) {
			t.Fatal(out, err)
		}
	}
	got, err := hex.DecodeString("")
	if err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}

func TestPartialAndErrors(t *testing.T) {
	for _, tc := range []struct {
		text string
		want error
	}{
		{"12f", hex.ErrLength},
		{"12xz", hex.InvalidByteError('x')},
		{"12x", hex.InvalidByteError('x')},
	} {
		got, err := decodeField([]byte{0xA5}, tc.text)
		if !errors.Is(err, tc.want) ||
			!bytes.Equal(got, []byte{0xA5, 0x12}) {
			t.Fatal(tc.text, got, err)
		}
		dst := make([]byte, hex.DecodedLen(len(tc.text)))
		n, err := hex.Decode(dst, []byte(tc.text))
		if n != 1 || dst[0] != 0x12 || !errors.Is(err, tc.want) {
			t.Fatal(tc.text, n, dst, err)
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
