package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"math/big"
	"testing"
)

func TestIntControls(t *testing.T) {
	// max=5 requires three bits: 7 is rejected, then 4 is accepted.
	v, err := rand.Int(bytes.NewReader([]byte{7, 4}), big.NewInt(5))
	if err != nil || v.Int64() != 4 {
		t.Fatal("rejection", err)
	}
	v, err = rand.Int(bytes.NewReader(nil), big.NewInt(1))
	if err != nil || v.Sign() != 0 {
		t.Fatal("singleton", err)
	}
	if _, err := rand.Int(bytes.NewReader(nil), big.NewInt(5)); !errors.Is(err, io.EOF) {
		t.Fatal("read error", err)
	}
}

func TestInvalidMax(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("nonpositive max accepted")
		}
	}()
	rand.Int(rand.Reader, big.NewInt(0))
}

func TestPrime(t *testing.T) {
	p, err := rand.Prime(rand.Reader, 64)
	if err != nil || p.BitLen() != 64 || !p.ProbablyPrime(32) {
		t.Fatal("prime shape", err)
	}
	if _, err := rand.Prime(rand.Reader, 1); err == nil {
		t.Fatal("invalid bit size")
	}
}
