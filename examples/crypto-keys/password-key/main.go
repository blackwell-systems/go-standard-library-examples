//go:build go1.24

package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::password-key[]
const (
	saltSize      = 16
	minIterations = 600_000
	maxIterations = 5_000_000
)

// passwordKey derives a 32-byte key from a password.
func passwordKey(password string,
	salt []byte, iter int) ([]byte, error) {
	if len(salt) != saltSize ||
		iter < minIterations || iter > maxIterations {
		return nil, errors.New("unacceptable parameters")
	}
	return pbkdf2.Key(sha256.New, password, salt, iter, 32)
}

// end::password-key[]

func run(w io.Writer) error {
	// tag::use[]
	// This password protects nothing. A real one comes from its user.
	const password = "correct horse battery staple"
	salt, otherSalt := make([]byte, saltSize), make([]byte, saltSize)
	rand.Read(salt)
	rand.Read(otherSalt)

	key, err := passwordKey(password, salt, minIterations)
	if err != nil {
		return err
	}
	for _, s := range [][]byte{salt, otherSalt} {
		k, err := passwordKey(password, s, minIterations)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, "same key:",
			subtle.ConstantTimeCompare(key, k) == 1)
	}
	_, err = passwordKey(password, salt, 0)
	fmt.Fprintln(w, "zero iterations:", err)
	// end::use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
