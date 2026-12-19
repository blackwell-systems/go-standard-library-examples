package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
)

// tag::agreement[]
func agree(curve ecdh.Curve) (bool, error) {
	a, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return false, err
	}
	b, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return false, err
	}
	peer, err := curve.NewPublicKey(b.PublicKey().Bytes())
	if err != nil {
		return false, err
	}
	left, err := a.ECDH(peer)
	if err != nil {
		return false, err
	}
	right, err := b.ECDH(a.PublicKey())
	if err != nil {
		return false, err
	}
	return bytes.Equal(left, right), nil
}

// end::agreement[]

func main() { ok, err := agree(ecdh.P256()); fmt.Println("matching secret:", ok && err == nil) }
