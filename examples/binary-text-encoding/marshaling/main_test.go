package main

import (
	"bytes"
	"encoding"
	"errors"
	"os"
	"testing"
	"unicode/utf8"
)

func TestRepresentations(t *testing.T) {
	v := Token{Payload: []byte{0xAB, 0xCD}}
	var bm encoding.BinaryMarshaler = v
	var tm encoding.TextMarshaler = v
	binary, err := bm.MarshalBinary()
	if err != nil || !bytes.Equal(binary, []byte{1, 0xAB, 0xCD}) {
		t.Fatal(binary, err)
	}
	text, err := tm.MarshalText()
	if err != nil || string(text) != "v1:abcd" || !utf8.Valid(text) {
		t.Fatal(text, err)
	}
	binaryAppend, err := v.AppendBinary(nil)
	if err != nil || !bytes.Equal(binaryAppend, binary) {
		t.Fatal(binaryAppend, err)
	}
	textAppend, err := v.AppendText(nil)
	if err != nil || !bytes.Equal(textAppend, text) {
		t.Fatal(textAppend, err)
	}
}

func TestAppenderOwnership(t *testing.T) {
	v := Token{Payload: []byte{0xAB, 0xCD}}
	for _, capacity := range []int{1, 32} {
		for _, tc := range []struct {
			append func([]byte) ([]byte, error)
			want   []byte
		}{
			{v.AppendBinary, []byte{'!', 1, 0xAB, 0xCD}},
			{v.AppendText, []byte("!v1:abcd")},
		} {
			prefix := make([]byte, 1, capacity)
			prefix[0] = '!'
			got, err := tc.append(prefix)
			if err != nil || !bytes.Equal(got, tc.want) ||
				string(prefix) != "!" {
				t.Fatal(got, err, prefix)
			}
			got[1] = 0
			if !bytes.Equal(v.Payload, []byte{0xAB, 0xCD}) {
				t.Fatal("receiver aliases output")
			}
		}
	}
}

func TestReceiverOwnershipAndPolicy(t *testing.T) {
	var v Token
	raw := []byte{1, 0xAB, 0xCD}
	var bu encoding.BinaryUnmarshaler = &v
	if err := bu.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	raw[1] = 0
	if !bytes.Equal(v.Payload, []byte{0xAB, 0xCD}) {
		t.Fatal("binary input retained")
	}
	text := []byte("v1:ABCD")
	var tu encoding.TextUnmarshaler = &v
	if err := tu.UnmarshalText(text); err != nil {
		t.Fatal(err)
	}
	text[3] = '0'
	if !bytes.Equal(v.Payload, []byte{0xAB, 0xCD}) {
		t.Fatal("text input retained")
	}
	for _, raw := range [][]byte{nil, {2, 0, 0}, {1, 0}, {1, 0, 0, 0}} {
		if err := bu.UnmarshalBinary(raw); !errors.Is(err, errToken) ||
			!bytes.Equal(v.Payload, []byte{0xAB, 0xCD}) {
			t.Fatal(raw, v, err)
		}
	}
	for _, raw := range []string{"v2:abcd", "v1:ab", "v1:abxz"} {
		if err := tu.UnmarshalText([]byte(raw)); err == nil ||
			!bytes.Equal(v.Payload, []byte{0xAB, 0xCD}) {
			t.Fatal(raw, v, err)
		}
	}
}

func TestInvalidReceiver(t *testing.T) {
	var v Token
	for _, appendValue := range []func([]byte) ([]byte, error){
		v.AppendBinary, v.AppendText,
	} {
		prefix := []byte("!")
		out, err := appendValue(prefix)
		if !errors.Is(err, errToken) || string(out) != "!" {
			t.Fatal(out, err)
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
