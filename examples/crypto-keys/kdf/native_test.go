//go:build go1.24

package main

import (
	"bytes"
	"crypto/hkdf"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func hx(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestHKDFRFC5869(t *testing.T) {
	// RFC 5869 Appendix A.1, public inputs.
	secret := bytes.Repeat([]byte{0x0b}, 22)
	salt := hx(t, "000102030405060708090a0b0c")
	info := string(hx(t, "f0f1f2f3f4f5f6f7f8f9"))
	wantPRK := hx(t, "077709362c2e32df0ddc3f0dc47bba6390b6c73bb50f9c3122ec844ad7c2b3e5")
	want := hx(t, "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865")
	prk, e := hkdf.Extract(sha256.New, secret, salt)
	if e != nil || !bytes.Equal(prk, wantPRK) {
		t.Fatal("extract", e)
	}
	key, e := hkdf.Expand(sha256.New, prk, info, 42)
	if e != nil || !bytes.Equal(key, want) {
		t.Fatal("expand", e)
	}
	combined, e := hkdf.Key(sha256.New, secret, salt, info, 42)
	if e != nil || !bytes.Equal(combined, want) {
		t.Fatal("key", e)
	}
	if _, e := hkdf.Expand(sha256.New, prk, info, 255*sha256.Size+1); e == nil {
		t.Fatal("length bound")
	}
}

func TestPBKDF2Vector(t *testing.T) {
	// RFC 7914 section 11, test-only iteration count, not production policy.
	want := hx(t, "55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc49ca9cccf179b645991664b39d77ef317c71b845b1e30bd509112041d3a19783")
	got, e := pbkdf2.Key(sha256.New, "passwd", []byte("salt"), 1, 64)
	if e != nil || !bytes.Equal(got, want) {
		t.Fatal("vector", e)
	}
}
