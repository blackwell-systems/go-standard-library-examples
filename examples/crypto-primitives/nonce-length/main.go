package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::open[]
// open checks a received nonce before using it.
func open(a cipher.AEAD,
	nonce, sealed, metadata []byte) ([]byte, error) {
	if len(nonce) != a.NonceSize() {
		return nil, errors.New("wrong nonce length")
	}
	return a.Open(nil, nonce, sealed, metadata)
}

// end::open[]

func run(w io.Writer) error {
	// tag::use[]
	key := make([]byte, 32)
	rand.Read(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	a, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	// This new key encrypts one message, so any nonce is unique.
	nonce := make([]byte, a.NonceSize())
	sealed := a.Seal(nil, nonce, []byte("oak"), nil)

	plain, err := open(a, nonce, sealed, nil)
	fmt.Fprintf(w, "12 bytes: %q %v\n", plain, err)
	plain, err = open(a, nonce[:8], sealed, nil)
	fmt.Fprintf(w, "8 bytes: %q %v\n", plain, err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
