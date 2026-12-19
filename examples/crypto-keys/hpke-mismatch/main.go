//go:build go1.26

package main

import (
	"crypto/hpke"
	"crypto/subtle"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	key, err := hpke.MLKEM768X25519().GenerateKey()
	if err != nil {
		return err
	}
	kdf, aead := hpke.HKDFSHA256(), hpke.AES128GCM()
	// tag::mismatch[]
	enc, s, err := hpke.NewSender(
		key.PublicKey(), kdf, aead, []byte("example.com upload v1"))
	if err != nil {
		return err
	}
	sealed, err := s.Seal(nil, []byte("oak"))
	if err != nil {
		return err
	}
	sent, err := s.Export("receipt", 32)
	if err != nil {
		return err
	}

	r, err := hpke.NewRecipient(
		enc, key, kdf, aead, []byte("example.com upload v2"))
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "NewRecipient:", err)
	received, err := r.Export("receipt", 32)
	fmt.Fprintln(w, "Export:", err)
	fmt.Fprintln(w, "same exported key:",
		subtle.ConstantTimeCompare(sent, received) == 1)
	_, err = r.Open(nil, sealed)
	fmt.Fprintln(w, "Open:", err)
	// end::mismatch[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
