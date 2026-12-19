package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"fmt"
)

// tag::public[]
func readPublic(p []byte) (ed25519.PublicKey, error) {
	if len(p) > 4096 {
		return nil, errors.New("key too large")
	}
	key, err := x509.ParsePKIXPublicKey(p)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("unexpected key type")
	}
	return pub, nil
}

// end::public[]

func main() {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		panic(e)
	}
	p, e := x509.MarshalPKIXPublicKey(pub)
	if e != nil {
		panic(e)
	}
	q, e := readPublic(p)
	if e != nil {
		panic(e)
	}
	encoded, e := x509.MarshalPKCS8PrivateKey(priv)
	if e != nil {
		panic(e)
	}
	restored, e := x509.ParsePKCS8PrivateKey(encoded)
	if e != nil {
		panic(e)
	}
	fmt.Println("public matches:", q.Equal(pub))
	fmt.Println("private matches:", restored.(ed25519.PrivateKey).Equal(priv))
}
