package main

import (
	"bytes"
	"encoding/base32"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

func TestRFC4648(t *testing.T) {
	// RFC 4648, section 10.
	inputs := []string{"", "f", "fo", "foo", "foob", "fooba", "foobar"}
	std := []string{"", "MY======", "MZXQ====", "MZXW6===",
		"MZXW6YQ=", "MZXW6YTB", "MZXW6YTBOI======"}
	hex := []string{"", "CO======", "CPNG====", "CPNMU===",
		"CPNMUOG=", "CPNMUOJ1", "CPNMUOJ1E8======"}
	for i, input := range inputs {
		for _, tc := range []struct {
			enc  *base32.Encoding
			want string
		}{
			{base32.StdEncoding, std[i]},
			{base32.HexEncoding, hex[i]},
			{base32.StdEncoding.WithPadding(base32.NoPadding),
				strings.TrimRight(std[i], "=")},
		} {
			got := tc.enc.EncodeToString([]byte(input))
			decoded, err := tc.enc.DecodeString(got)
			if got != tc.want || tc.enc.EncodedLen(len(input)) != len(got) ||
				tc.enc.DecodedLen(len(got)) < len(input) ||
				err != nil || string(decoded) != input {
				t.Fatal(input, got, decoded, err)
			}
		}
	}
	if base32.StdPadding != '=' || base32.NoPadding != -1 {
		t.Fatal("padding constants")
	}
}

func TestStreamsAndTail(t *testing.T) {
	var b bytes.Buffer
	if err := encodeChunks(&b, "f", "oo", "bar"); err != nil {
		t.Fatal(err)
	}
	if b.String() != "MZXW6YTBOI======" {
		t.Fatal(b.String())
	}
	r := iotest.OneByteReader(strings.NewReader("MZXW6YTB\r\nOI======"))
	got, err := io.ReadAll(base32.NewDecoder(base32.StdEncoding, r))
	if err != nil || string(got) != "foobar" {
		t.Fatal(got, err)
	}
}

func TestMalformed(t *testing.T) {
	got, err := base32.StdEncoding.DecodeString("MY======")
	if err != nil || string(got) != "f" {
		t.Fatal(got, err)
	}
	got, err = base32.StdEncoding.DecodeString("MZXW6YTB$")
	var corrupt base32.CorruptInputError
	if !errors.As(err, &corrupt) || string(got) != "fooba" ||
		corrupt.Error() == "" {
		t.Fatal(got, err)
	}
	got, err = base32.StdEncoding.DecodeString("MY==\r\n====")
	if err != nil || string(got) != "f" {
		t.Fatal(got, err)
	}
}

func TestAcceptedDamage(t *testing.T) {
	raw := base32.StdEncoding.WithPadding(base32.NoPadding)
	for _, text := range []string{"M", "MZX", "MZXW6Y"} {
		got, err := raw.DecodeString(text)
		if err != nil || len(got) != 0 {
			t.Fatal(text, got, err)
		}
	}
	got, err := base32.StdEncoding.DecodeString("MZ======")
	if err != nil || string(got) != "f" {
		t.Fatal(got, err)
	}
	_, err = base32.StdEncoding.DecodeString("MZXW6\n$==")
	if !errors.Is(err, base32.CorruptInputError(5)) {
		t.Fatal(err)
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
