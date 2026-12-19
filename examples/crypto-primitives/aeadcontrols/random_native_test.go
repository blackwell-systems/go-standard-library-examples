//go:build go1.24

package aeadcontrols

import (
	"crypto/cipher"
	"testing"
)

func TestRandomNonceStorage(t *testing.T) {
	a, e := cipher.NewGCMWithRandomNonce(newBlock(t))
	if e != nil || a.NonceSize() != 0 || a.Overhead() != 28 {
		t.Fatal("format", e)
	}
	checkStorage(t, a)
}

type wrappedBlock struct{ cipher.Block }

func TestRandomNonceRequiresAESImplementation(t *testing.T) {
	if _, e := cipher.NewGCMWithRandomNonce(wrappedBlock{newBlock(t)}); e == nil {
		t.Fatal("wrapped block accepted")
	}
}
