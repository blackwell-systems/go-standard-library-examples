//go:build go1.24

package main

import (
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"io"
	"os"
)

// tag::derive[]
// deriveKeys computes two independent 32-byte keys from one secret.
func deriveKeys(secret []byte) (record, index []byte, err error) {
	record, err = hkdf.Key(
		sha256.New, secret, nil, "example.com record key v1", 32)
	if err != nil {
		return nil, nil, err
	}
	index, err = hkdf.Key(
		sha256.New, secret, nil, "example.com index key v1", 32)
	if err != nil {
		return nil, nil, err
	}
	return record, index, nil
}

// end::derive[]

func run(w io.Writer) error {
	// tag::use[]
	secret := make([]byte, 32)
	rand.Read(secret)
	record, index, err := deriveKeys(secret)
	if err != nil {
		return err
	}
	again, _, err := deriveKeys(secret)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "bytes:", len(record), len(index))
	fmt.Fprintln(w, "same key for both labels:",
		subtle.ConstantTimeCompare(record, index) == 1)
	fmt.Fprintln(w, "same key when derived again:",
		subtle.ConstantTimeCompare(record, again) == 1)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
