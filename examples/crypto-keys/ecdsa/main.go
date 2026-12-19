package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

// tag::signature[]
func verify(pub *ecdsa.PublicKey, msg, sig []byte) bool {
	digest := sha256.Sum256(msg)
	return ecdsa.VerifyASN1(pub, digest[:], sig)
}

// end::signature[]

func main() {
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		panic(e)
	}
	msg := []byte("approved record")
	digest := sha256.Sum256(msg)
	sig, e := ecdsa.SignASN1(rand.Reader, k, digest[:])
	if e != nil {
		panic(e)
	}
	fmt.Println("message verified:", verify(&k.PublicKey, msg, sig))
	fmt.Println("changed rejected:", !verify(&k.PublicKey, []byte("changed record"), sig))
}
