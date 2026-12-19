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
	// tag::contexts[]
	kdf, aead := hpke.HKDFSHA256(), hpke.AES128GCM()
	info := []byte("example.com upload v1")
	enc, s, err := hpke.NewSender(key.PublicKey(), kdf, aead, info)
	if err != nil {
		return err
	}
	// The sender transmits enc before the first message.
	r, err := hpke.NewRecipient(enc, key, kdf, aead, info)
	if err != nil {
		return err
	}
	// end::contexts[]

	// tag::order[]
	one, err := s.Seal([]byte("part 1"), []byte("oak"))
	if err != nil {
		return err
	}
	two, err := s.Seal([]byte("part 2"), []byte("elm"))
	if err != nil {
		return err
	}
	for _, m := range []struct {
		aad        string
		ciphertext []byte
	}{
		{"part 2", two}, // Too early.
		{"part 9", one}, // Wrong associated data.
		{"part 1", one},
		{"part 1", one}, // Again.
		{"part 2", two},
	} {
		plain, err := r.Open([]byte(m.aad), m.ciphertext)
		fmt.Fprintf(w, "%s: %q %v\n", m.aad, plain, err)
	}
	// end::order[]

	// tag::export[]
	const label = "example.com receipt key v1"
	a, err := s.Export(label, 32)
	if err != nil {
		return err
	}
	b, err := r.Export(label, 32)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "same exported key:",
		subtle.ConstantTimeCompare(a, b) == 1)
	// end::export[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
