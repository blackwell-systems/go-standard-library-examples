//go:build go1.24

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

const limit = 4096

// tag::new[]
// newAEAD returns AES-256-GCM with a new random key.
func newAEAD() (cipher.AEAD, error) {
	key := make([]byte, 32)
	rand.Read(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// end::new[]

// tag::admit[]
// admit opens a packet of at most limit plaintext bytes.
func admit(a cipher.AEAD, packet, metadata []byte) ([]byte, error) {
	if len(packet) < a.Overhead() ||
		len(packet) > limit+a.Overhead() || len(metadata) > limit {
		return nil, errors.New("unacceptable size")
	}
	return a.Open(nil, nil, packet, metadata)
}

// end::admit[]

func run(w io.Writer) error {
	// tag::use[]
	a, err := newAEAD()
	if err != nil {
		return err
	}
	metadata := []byte("record:v1")
	packet := a.Seal(nil, nil, []byte("oak"), metadata)
	fmt.Fprintln(w, "packet bytes:", len(packet))

	plain, err := admit(a, packet, metadata)
	fmt.Fprintf(w, "original: %q %v\n", plain, err)

	plain, err = admit(a, packet, []byte("record:v2"))
	fmt.Fprintf(w, "other metadata: %q %v\n", plain, err)

	plain, err = admit(a, packet, metadata)
	fmt.Fprintf(w, "second time: %q %v\n", plain, err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
