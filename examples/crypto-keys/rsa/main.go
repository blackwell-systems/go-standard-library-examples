package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"fmt"
)

// tag::pss[]
func signRecord(key *rsa.PrivateKey, msg []byte) ([]byte, error) {
	digest := sha256.Sum256(msg)
	opts := &rsa.PSSOptions{
		SaltLength: rsa.PSSSaltLengthEqualsHash,
		Hash:       crypto.SHA256,
	}
	return rsa.SignPSS(rand.Reader, key, crypto.SHA256, digest[:], opts)
}

// end::pss[]

func main() {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		panic(e)
	}
	msg := []byte("record")
	sig, e := signRecord(k, msg)
	if e != nil {
		panic(e)
	}
	h := sha256.Sum256(msg)
	opts := &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA256}
	fmt.Println("PSS verified:", rsa.VerifyPSS(&k.PublicKey, crypto.SHA256, h[:], sig, opts) == nil)
	label := []byte("fixture")
	ct, e := rsa.EncryptOAEP(sha256.New(), rand.Reader, &k.PublicKey, msg, label)
	if e != nil {
		panic(e)
	}
	p, e := rsa.DecryptOAEP(sha256.New(), nil, k, ct, label)
	if e != nil {
		panic(e)
	}
	fmt.Println("OAEP opened:", string(p) == string(msg))
}
