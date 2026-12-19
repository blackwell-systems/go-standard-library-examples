//go:build go1.24

package main

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"os"
)

// tag::session-key[]
// sessionKey combines own with the public key received from the peer.
// Both sides pass the two public encodings in the same order.
func sessionKey(own *ecdh.PrivateKey,
	peer, first, second []byte) ([]byte, error) {
	pub, err := own.Curve().NewPublicKey(peer)
	if err != nil {
		return nil, err
	}
	secret, err := own.ECDH(pub)
	if err != nil {
		return nil, err
	}
	info := "example session key v1" + string(first) + string(second)
	return hkdf.Key(sha256.New, secret, nil, info, 32)
}

// end::session-key[]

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
	// Only these encodings travel between the two sides.
	pubA, pubB := a.PublicKey().Bytes(), b.PublicKey().Bytes()

	keyA, err := sessionKey(a, pubB, pubA, pubB)
	if err != nil {
		return false, err
	}
	keyB, err := sessionKey(b, pubA, pubA, pubB)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(keyA, keyB) == 1, nil
}

// end::agreement[]

func run(w io.Writer) error {
	ok, err := agree(ecdh.X25519())
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "same key on both sides:", ok)
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
