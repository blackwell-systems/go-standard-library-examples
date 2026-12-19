//go:build go1.26

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/fips140"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::mode[]
	fmt.Fprintln(w, "module:", fips140.Version())
	fmt.Fprintln(w, "enabled:", fips140.Enabled())
	fmt.Fprintln(w, "enforced:", fips140.Enforced())

	key := make([]byte, 32)
	rand.Read(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	_, err = cipher.NewGCM(block)
	fmt.Fprintln(w, "NewGCM available:", err == nil)
	_, err = cipher.NewGCMWithRandomNonce(block)
	fmt.Fprintln(w, "NewGCMWithRandomNonce available:", err == nil)
	// end::mode[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
