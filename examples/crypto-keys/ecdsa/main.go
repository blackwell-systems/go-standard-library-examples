package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// tag::signature[]
func sign(key *ecdsa.PrivateKey, msg []byte) ([]byte, error) {
	digest := sha256.Sum256(msg)
	return ecdsa.SignASN1(rand.Reader, key, digest[:])
}

func verify(pub *ecdsa.PublicKey, msg, sig []byte) bool {
	digest := sha256.Sum256(msg)
	return ecdsa.VerifyASN1(pub, digest[:], sig)
}

// end::signature[]

func run(w io.Writer) error {
	// tag::use[]
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	msg := []byte("record:oak")
	sig, err := sign(key, msg)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "original:", verify(&key.PublicKey, msg, sig))
	changed := []byte("record:elm")
	fmt.Fprintln(w, "changed:", verify(&key.PublicKey, changed, sig))
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
