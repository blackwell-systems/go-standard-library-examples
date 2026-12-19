//go:build go1.24

package main

import (
	"bytes"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
)

// tag::derive[]
func main() {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		panic(err)
	}
	key, err := hkdf.Key(sha256.New, secret, nil, "record:v1", 32)
	if err != nil {
		panic(err)
	}
	other, err := hkdf.Key(sha256.New, secret, nil, "index:v1", 32)
	if err != nil {
		panic(err)
	}
	fmt.Println("lengths:", len(key) == 32 && len(other) == 32)
	distinct := !bytes.Equal(key, other)
	fmt.Println("separate labels for this input:", distinct)
}

// end::derive[]
