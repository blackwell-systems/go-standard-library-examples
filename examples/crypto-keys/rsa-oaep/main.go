package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::oaep[]
	key, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		return err
	}
	pub := &key.PublicKey
	label := []byte("example.com backup key v1")

	dataKey := make([]byte, 32)
	rand.Read(dataKey)
	sealed, err := rsa.EncryptOAEP(
		sha256.New(), rand.Reader, pub, dataKey, label)
	if err != nil {
		return err
	}
	opened, err := rsa.DecryptOAEP(sha256.New(), nil, key, sealed, label)
	fmt.Fprintln(w, "bytes:", len(dataKey), len(sealed), len(opened), err)

	_, err = rsa.DecryptOAEP(
		sha256.New(), nil, key, sealed, []byte("other"))
	fmt.Fprintln(w, "other label:", err)
	// end::oaep[]

	// tag::limit[]
	limit := pub.Size() - 2*sha256.Size - 2
	_, err = rsa.EncryptOAEP(
		sha256.New(), rand.Reader, pub, make([]byte, limit), label)
	fmt.Fprintln(w, limit, "bytes:", err)
	_, err = rsa.EncryptOAEP(
		sha256.New(), rand.Reader, pub, make([]byte, limit+1), label)
	fmt.Fprintln(w, limit+1, "bytes too long:",
		errors.Is(err, rsa.ErrMessageTooLong))
	// end::limit[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
