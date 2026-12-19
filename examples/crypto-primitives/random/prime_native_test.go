//go:build go1.26

package main

import (
	"crypto/rand"
	"errors"
	"testing"
)

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("injected reader called")
}
func TestPrimeDefaultReader(t *testing.T) {
	// Go 1.26+ default only: do not enable cryptocustomrand.
	// Small prime is strictly a test of the API contract.
	p, err := rand.Prime(failingReader{}, 64)
	if err != nil || p.BitLen() != 64 || !p.ProbablyPrime(32) {
		t.Fatal("default reader policy", err)
	}
}
