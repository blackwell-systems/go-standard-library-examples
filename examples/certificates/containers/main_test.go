package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"testing"
)

func TestEd25519Containers(t *testing.T) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	p, e := x509.MarshalPKIXPublicKey(pub)
	if e != nil {
		t.Fatal(e)
	}
	got, e := readPublic(p)
	if e != nil || !got.Equal(pub) {
		t.Fatal(e)
	}
	secret, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		t.Fatal(e)
	}
	k, e := x509.ParsePKCS8PrivateKey(secret)
	if e != nil || !k.(ed25519.PrivateKey).Equal(priv) {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{nil, secret, append(p, 0), make([]byte, 4097)} {
		if k, e := readPublic(bad); e == nil || k != nil {
			t.Fatal("invalid public key admitted")
		}
	}
}
func TestECContainer(t *testing.T) {
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	p, e := x509.MarshalECPrivateKey(k)
	if e != nil {
		t.Fatal(e)
	}
	got, e := x509.ParseECPrivateKey(p)
	if e != nil || !got.Equal(k) {
		t.Fatal(e)
	}
	if _, e = x509.ParsePKCS8PrivateKey(p); e == nil {
		t.Fatal("wrong container")
	}
	pub, e := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = readPublic(pub); e == nil {
		t.Fatal("wrong key type")
	}
}
func TestRSAContainers(t *testing.T) {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	p := x509.MarshalPKCS1PrivateKey(k)
	got, e := x509.ParsePKCS1PrivateKey(p)
	if e != nil || !got.Equal(k) {
		t.Fatal(e)
	}
	q := x509.MarshalPKCS1PublicKey(&k.PublicKey)
	pub, e := x509.ParsePKCS1PublicKey(q)
	if e != nil || !pub.Equal(&k.PublicKey) {
		t.Fatal(e)
	}
	if _, e = x509.ParsePKIXPublicKey(q); e == nil {
		t.Fatal("wrong container")
	}
}
