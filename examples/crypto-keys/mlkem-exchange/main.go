//go:build go1.24

package main

import (
	"bytes"
	"crypto/mlkem"
	"crypto/subtle"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::exchange[]
	// The recipient creates a key and publishes the public half.
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		return err
	}
	public := dk.EncapsulationKey().Bytes()

	// The sender obtains a key and a ciphertext to send back.
	ek, err := mlkem.NewEncapsulationKey768(public)
	if err != nil {
		return err
	}
	senderKey, ciphertext := ek.Encapsulate()
	fmt.Fprintln(w, "bytes:",
		len(public), len(ciphertext), len(senderKey))
	// end::exchange[]

	// tag::decapsulate[]
	changed := bytes.Clone(ciphertext)
	changed[0] ^= 1
	for _, c := range []struct {
		name       string
		ciphertext []byte
	}{
		{"original", ciphertext},
		{"shortened", ciphertext[1:]},
		{"changed", changed},
	} {
		key, err := dk.Decapsulate(c.ciphertext)
		same := subtle.ConstantTimeCompare(key, senderKey) == 1
		fmt.Fprintf(w, "%s: %d bytes, same: %v, error: %v\n",
			c.name, len(key), same, err)
	}
	// end::decapsulate[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
