package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
)

// tag::pss[]
var pss = &rsa.PSSOptions{
	SaltLength: rsa.PSSSaltLengthEqualsHash,
	Hash:       crypto.SHA256,
}

func signRecord(key *rsa.PrivateKey, msg []byte) ([]byte, error) {
	digest := sha256.Sum256(msg)
	return rsa.SignPSS(rand.Reader, key, crypto.SHA256, digest[:], pss)
}

func verifyRecord(pub *rsa.PublicKey, msg, sig []byte) error {
	digest := sha256.Sum256(msg)
	return rsa.VerifyPSS(pub, crypto.SHA256, digest[:], sig, pss)
}

// end::pss[]

func run(w io.Writer) error {
	// tag::pss-use[]
	key, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		return err
	}
	sig, err := signRecord(key, []byte("record:oak"))
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "signature bytes:", len(sig))
	fmt.Fprintln(w, "original:",
		verifyRecord(&key.PublicKey, []byte("record:oak"), sig))
	fmt.Fprintln(w, "changed:",
		verifyRecord(&key.PublicKey, []byte("record:elm"), sig))
	// end::pss-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
