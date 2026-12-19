package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"testing"
)

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, e := hex.DecodeString(s)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestAESBlock(t *testing.T) {
	// FIPS 197 AES-128 example, public test-only key and block.
	key := unhex(t, "000102030405060708090a0b0c0d0e0f")
	plain := unhex(t, "00112233445566778899aabbccddeeff")
	want := unhex(t, "69c4e0d86a7b0430d8cdb78070b4c55a")
	b, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, aes.BlockSize)
	b.Encrypt(out, plain)
	if !bytes.Equal(out, want) {
		t.Fatal("vector")
	}
	b.Decrypt(out, out)
	if !bytes.Equal(out, plain) {
		t.Fatal("inverse")
	}
	if _, err := aes.NewCipher(make([]byte, 15)); err == nil {
		t.Fatal("key length")
	}
}

func TestExplicitNonceVector(t *testing.T) {
	// Public GCM known-answer vector; fixed zero key/nonce only here.
	b, e := aes.NewCipher(make([]byte, 16))
	if e != nil {
		t.Fatal(e)
	}
	a, e := cipher.NewGCM(b)
	if e != nil {
		t.Fatal(e)
	}
	p := make([]byte, 16)
	nonce := make([]byte, 12)
	want := unhex(t, "0388dace60b6a392f328c2b971b2fe78ab6e47d42cec13bdf53a67b21257bddf")
	out := a.Seal([]byte("id:"), nonce, p, nil)
	if string(out[:3]) != "id:" || !bytes.Equal(out[3:], want) {
		t.Fatal("vector")
	}
	got, e := a.Open([]byte("id:"), nonce, out[3:], nil)
	if e != nil || string(got[:3]) != "id:" || !bytes.Equal(got[3:], p) {
		t.Fatal("open", e)
	}
}
