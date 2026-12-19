package main

import (
	"bytes"
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestRFC4648(t *testing.T) {
	// RFC 4648, section 10.
	inputs := []string{"", "f", "fo", "foo", "foob", "fooba", "foobar"}
	want := []string{"", "Zg==", "Zm8=", "Zm9v",
		"Zm9vYg==", "Zm9vYmE=", "Zm9vYmFy"}
	for i, input := range inputs {
		for _, enc := range []*base64.Encoding{
			base64.StdEncoding, base64.URLEncoding,
			base64.RawStdEncoding, base64.RawURLEncoding,
		} {
			expected := want[i]
			if enc == base64.RawStdEncoding || enc == base64.RawURLEncoding {
				expected = strings.TrimRight(expected, "=")
			}
			got := enc.EncodeToString([]byte(input))
			decoded, err := enc.DecodeString(got)
			if got != expected || enc.EncodedLen(len(input)) != len(got) ||
				enc.DecodedLen(len(got)) < len(input) ||
				err != nil || string(decoded) != input {
				t.Fatal(input, got, decoded, err)
			}
		}
	}
}

func TestAlphabetAndPadding(t *testing.T) {
	if got := variants([]byte{0xFB, 0xFF}); got != [4]string{
		"+/8=", "-_8=", "+/8", "-_8",
	} {
		t.Fatal(got)
	}
	if _, err := base64.StdEncoding.DecodeString("-_8="); err == nil {
		t.Fatal("wrong alphabet accepted")
	}
	if _, err := base64.RawStdEncoding.DecodeString("+/8="); err == nil {
		t.Fatal("unexpected padding accepted")
	}
	custom := base64.StdEncoding.WithPadding('.')
	if got := custom.EncodeToString([]byte("f")); got != "Zg.." {
		t.Fatal(got)
	}
	if got := base64.StdEncoding.EncodeToString([]byte("f")); got != "Zg==" {
		t.Fatal("original encoding changed", got)
	}
	if base64.StdPadding != '=' || base64.NoPadding != -1 {
		t.Fatal("padding constants")
	}
}

func expectPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	fn()
}

func TestInvalidConfiguration(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	for _, invalid := range []string{
		alphabet[:63], alphabet[:63] + "A", alphabet[:63] + "\n",
	} {
		expectPanic(t, func() { base64.NewEncoding(invalid) })
	}
	for _, padding := range []rune{'A', '\n', '\r', -2, 256} {
		expectPanic(t, func() { base64.StdEncoding.WithPadding(padding) })
	}
}

func TestPinnedPaddingAlphabetConstruction(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+="
	// Go 1.27.4 accepts this constructor despite the documented restriction.
	// Choose distinct padding before using the encoding.
	enc := base64.NewEncoding(alphabet)
	expectPanic(t, func() { enc.WithPadding('=') })
	got := enc.WithPadding('.').EncodeToString([]byte{0xFF, 0xFF, 0xFF})
	if got != "====" {
		t.Fatal(got)
	}
}

func TestPaddingInAlphabetChangesLength(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+="
	enc := base64.NewEncoding(alphabet)
	text := enc.EncodeToString([]byte{0xFF, 0xFF})
	got, err := enc.DecodeString(text)
	if err != nil || len(got) != 3 {
		t.Fatal(text, got, err)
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
