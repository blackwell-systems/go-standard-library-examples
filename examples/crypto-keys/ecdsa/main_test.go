package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"testing"
)

func TestSignatureBoundary(t *testing.T) {
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	other, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	msg := []byte("approved record")
	digest := sha256.Sum256(msg)
	sig, e := ecdsa.SignASN1(rand.Reader, k, digest[:])
	if e != nil || !verify(&k.PublicKey, msg, sig) {
		t.Fatal(e)
	}
	if verify(&other.PublicKey, msg, sig) || verify(&k.PublicKey, []byte("changed"), sig) || verify(&k.PublicKey, msg, append(append([]byte(nil), sig...), 0)) || verify(&k.PublicKey, msg, sig[:len(sig)-1]) {
		t.Fatal("invalid signature admitted")
	}
}
func TestAgreementConversion(t *testing.T) {
	a, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	ak, e := a.ECDH()
	if e != nil {
		t.Fatal(e)
	}
	bk, e := b.ECDH()
	if e != nil {
		t.Fatal(e)
	}
	bp, e := b.PublicKey.ECDH()
	if e != nil || !bp.Equal(bk.PublicKey()) {
		t.Fatal(e)
	}
	x, e := ak.ECDH(bp)
	if e != nil {
		t.Fatal(e)
	}
	y, e := bk.ECDH(ak.PublicKey())
	if e != nil || string(x) != string(y) {
		t.Fatal("agreement", e)
	}
}
