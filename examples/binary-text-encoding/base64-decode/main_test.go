package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"testing"
)

func TestCanonicalPolicy(t *testing.T) {
	for _, text := range []string{"Zh==", "Zg==\r\n", "Z g==", "Zg"} {
		if got, err := decodeCanonical(text); got != nil || err == nil {
			t.Fatal(text, got, err)
		}
	}
	got, err := decodeCanonical("Zg==")
	if err != nil || string(got) != "f" {
		t.Fatal(got, err)
	}
	for _, text := range []string{"Zg==", "Zg==\r\n"} {
		got, err := base64.StdEncoding.Strict().DecodeString(text)
		if err != nil || string(got) != "f" {
			t.Fatal(text, got, err)
		}
	}
	ordinary, err := base64.StdEncoding.DecodeString("Zh==")
	if err != nil || string(ordinary) != "f" {
		t.Fatal(ordinary, err)
	}
	if _, err := base64.StdEncoding.Strict().DecodeString("Zh=="); err == nil {
		t.Fatal("strict accepted nonzero pad bits")
	}
}

func TestBuffersAndAppend(t *testing.T) {
	enc := base64.StdEncoding
	raw := []byte("foo")
	buf := make([]byte, enc.EncodedLen(len(raw)))
	enc.Encode(buf, raw)
	dst := make([]byte, enc.DecodedLen(len(buf)))
	n, err := enc.Decode(dst, buf)
	if string(buf) != "Zm9v" || n != 3 || err != nil || !bytes.Equal(dst[:n], raw) {
		t.Fatal(buf, dst, n, err)
	}
	for _, capacity := range []int{1, 32} {
		prefix := make([]byte, 1, capacity)
		prefix[0] = '!'
		got := enc.AppendEncode(prefix, raw)
		if string(got) != "!Zm9v" || string(prefix) != "!" {
			t.Fatal(got, prefix)
		}
		got, err := decodeInto(prefix, "Zm9v$")
		var corrupt base64.CorruptInputError
		if string(got) != "!foo" || string(prefix) != "!" ||
			!errors.As(err, &corrupt) || corrupt != 4 {
			t.Fatal(got, err)
		}
	}
}

func TestPinnedCorruptionOffset(t *testing.T) {
	for _, tc := range []struct {
		text string
		want base64.CorruptInputError
	}{
		{"Zm9v$", 4}, {"Zm9v\r\n$", 6},
	} {
		got, err := base64.StdEncoding.DecodeString(tc.text)
		var corrupt base64.CorruptInputError
		if !errors.As(err, &corrupt) || corrupt != tc.want ||
			string(got) != "foo" || corrupt.Error() == "" {
			t.Fatal(tc, got, err)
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
