//go:build go1.26

package main

import (
	"crypto/hpke"
	"fmt"
	"io"
	"os"
)

// tag::single[]
// Both sides must use the same suite and the same info.
var (
	kem  = hpke.MLKEM768X25519()
	kdf  = hpke.HKDFSHA256()
	aead = hpke.AES128GCM()
	info = []byte("example.com acknowledgment v1")
)

func seal(recipient, msg []byte) ([]byte, error) {
	pub, err := kem.NewPublicKey(recipient)
	if err != nil {
		return nil, err
	}
	return hpke.Seal(pub, kdf, aead, info, msg)
}

func open(key hpke.PrivateKey, sealed []byte) ([]byte, error) {
	return hpke.Open(key, kdf, aead, info, sealed)
}

// end::single[]

func run(w io.Writer) error {
	// tag::use[]
	key, err := kem.GenerateKey()
	if err != nil {
		return err
	}
	public := key.PublicKey().Bytes()

	msg := []byte("record accepted")
	sealed, err := seal(public, msg)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "public key bytes:", len(public))
	fmt.Fprintln(w, "added bytes:", len(sealed)-len(msg))

	plain, err := open(key, sealed)
	fmt.Fprintf(w, "original: %q %v\n", plain, err)
	sealed[len(sealed)-1] ^= 1
	plain, err = open(key, sealed)
	fmt.Fprintf(w, "changed: %q %v\n", plain, err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
