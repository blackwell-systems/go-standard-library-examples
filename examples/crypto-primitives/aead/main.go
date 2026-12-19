//go:build go1.24

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

const limit = 4096

// tag::admit[]
func admit(a cipher.AEAD, packet, metadata []byte) ([]byte, error) {
	if a.NonceSize() != 0 || a.Overhead() != 28 {
		return nil, errors.New("unexpected format")
	}
	if len(packet) < a.Overhead() ||
		len(packet) > limit+a.Overhead() || len(metadata) > limit {
		return nil, errors.New("size")
	}
	plain, err := a.Open(nil, nil, packet, metadata)
	if err != nil {
		return nil, err
	}
	return plain, nil
}

// end::admit[]

func newAEAD() (cipher.AEAD, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func main() {
	a, err := newAEAD()
	if err != nil {
		panic(err)
	}
	metadata := []byte("record:v1")
	packet := a.Seal(nil, nil, []byte("oak"), metadata)
	plain, err := admit(a, packet, metadata)
	fmt.Println("accepted:", err == nil && string(plain) == "oak")
	_, err = admit(a, packet, []byte("record:v2"))
	fmt.Println("wrong metadata rejected:", err != nil)
	_, err = admit(a, packet, metadata)
	fmt.Println("replay also authenticates:", err == nil)
}
