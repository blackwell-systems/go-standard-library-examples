//go:build go1.27

package main

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"testing"
)

func TestNativeRawAndDeterministic(t *testing.T) {
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	p, e := k.Bytes()
	if e != nil {
		t.Fatal(e)
	}
	restored, e := ecdsa.ParseRawPrivateKey(elliptic.P256(), p)
	if e != nil || !restored.Equal(k) {
		t.Fatal(e)
	}
	q, e := k.PublicKey.Bytes()
	if e != nil {
		t.Fatal(e)
	}
	pub, e := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), q)
	if e != nil || !pub.Equal(&k.PublicKey) {
		t.Fatal(e)
	}
	if _, e = ecdsa.ParseRawPrivateKey(elliptic.P256(), make([]byte, len(p))); e == nil {
		t.Fatal("zero scalar")
	}
	if _, e = ecdsa.ParseUncompressedPublicKey(elliptic.P256(), q[:len(q)-1]); e == nil {
		t.Fatal("truncated public key")
	}
	h := sha256.Sum256([]byte("sample"))
	a, e := k.Sign(nil, h[:], crypto.SHA256)
	if e != nil {
		t.Fatal(e)
	}
	b, e := restored.Sign(nil, h[:], crypto.SHA256)
	if e != nil || !bytes.Equal(a, b) || !ecdsa.VerifyASN1(pub, h[:], a) {
		t.Fatal("deterministic signature", e)
	}
	if _, e = k.Sign(nil, h[:], crypto.SHA512); e == nil {
		t.Fatal("incorrect digest length")
	}
}
