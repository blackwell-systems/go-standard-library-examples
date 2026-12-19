package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"testing"
)

func TestAgreementAndEncoding(t *testing.T) {
	for _, c := range []ecdh.Curve{ecdh.P256(), ecdh.P384(), ecdh.P521(), ecdh.X25519()} {
		ok, err := agree(c)
		if err != nil || !ok {
			t.Fatal("agreement", err)
		}
		k, err := c.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		p, err := c.NewPrivateKey(k.Bytes())
		if err != nil || !k.Equal(p) || !k.PublicKey().Equal(p.PublicKey()) {
			t.Fatal("private round trip", err)
		}
		if _, err = c.NewPublicKey([]byte{1}); err == nil {
			t.Fatal("invalid public key")
		}
	}
}

func TestWrongCurveAndLowOrder(t *testing.T) {
	a, e := ecdh.P256().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ecdh.P384().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.ECDH(b.PublicKey()); e == nil {
		t.Fatal("curve mismatch")
	}
	x, e := ecdh.X25519().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	zero, e := ecdh.X25519().NewPublicKey(make([]byte, 32))
	if e != nil {
		t.Fatal("encoding", e)
	}
	if _, e = x.ECDH(zero); e == nil {
		t.Fatal("low-order peer")
	}
}
