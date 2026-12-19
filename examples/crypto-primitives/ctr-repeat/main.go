package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::repeat[]
	key, iv := make([]byte, 32), make([]byte, aes.BlockSize)
	rand.Read(key)
	rand.Read(iv)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	known := []byte("pay  10 to Alice")
	secret := []byte("pay 900 to Carol")
	c1, c2 := make([]byte, len(known)), make([]byte, len(secret))
	cipher.NewCTR(block, iv).XORKeyStream(c1, known)
	cipher.NewCTR(block, iv).XORKeyStream(c2, secret) // Wrong: same IV.

	// Someone without the key combines what is public or known.
	found := make([]byte, len(secret))
	subtle.XORBytes(found, c1, c2)
	subtle.XORBytes(found, found, known)
	fmt.Fprintf(w, "recovered without the key: %s\n", found)
	// end::repeat[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
