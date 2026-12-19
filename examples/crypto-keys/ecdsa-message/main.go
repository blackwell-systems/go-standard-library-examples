package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	// tag::message[]
	signed := []byte("transfer from account 1234567890 to Alice")
	other := []byte("transfer from account 1234567890 to Mallory")

	// Wrong: the argument must be a digest, not the message.
	sig, err := ecdsa.SignASN1(rand.Reader, key, signed)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "other message accepted:",
		ecdsa.VerifyASN1(&key.PublicKey, other, sig))
	// end::message[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
