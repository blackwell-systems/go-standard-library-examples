package aeadcontrols

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"testing"
)

func newBlock(t *testing.T) cipher.Block {
	t.Helper()
	key := make([]byte, 32)
	if _, e := rand.Read(key); e != nil {
		t.Fatal(e)
	}
	b, e := aes.NewCipher(key)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func TestGCMParameters(t *testing.T) {
	b := newBlock(t)
	for _, n := range []int{1, 8, 12, 16} {
		a, e := cipher.NewGCMWithNonceSize(b, n)
		if e != nil || a.NonceSize() != n || a.Overhead() != 16 {
			t.Fatalf("nonce %d: %v", n, e)
		}
	}
	for _, n := range []int{0, -1} {
		if _, e := cipher.NewGCMWithNonceSize(b, n); e == nil {
			t.Fatal("invalid nonce length", n)
		}
	}
	for n := 12; n <= 16; n++ {
		a, e := cipher.NewGCMWithTagSize(b, n)
		if e != nil || a.NonceSize() != 12 || a.Overhead() != n {
			t.Fatalf("tag %d: %v", n, e)
		}
	}
	for _, n := range []int{0, 11, 17} {
		if _, e := cipher.NewGCMWithTagSize(b, n); e == nil {
			t.Fatal("invalid tag length", n)
		}
	}
}

func checkStorage(t *testing.T, a cipher.AEAD) {
	t.Helper()
	nonce := make([]byte, a.NonceSize())
	if _, e := rand.Read(nonce); e != nil {
		t.Fatal(e)
	}
	msg := []byte("synthetic record")
	aad := []byte("fixture-purpose")
	buf := make([]byte, len(msg), len(msg)+a.Overhead())
	copy(buf, msg)
	packet := a.Seal(buf[:0], nonce, buf, aad)
	if len(packet) != len(msg)+a.Overhead() {
		t.Fatal("packet length")
	}
	saved := bytes.Clone(packet)
	plain, e := a.Open(packet[:0], nonce, packet, aad)
	if e != nil || !bytes.Equal(plain, msg) {
		t.Fatal("in-place", e)
	}
	// The second opening consumes an independent packet copy.
	prefix := []byte("prefix:")
	got, e := a.Open(bytes.Clone(prefix), nonce, saved, aad)
	if e != nil || !bytes.Equal(got, append(bytes.Clone(prefix), msg...)) {
		t.Fatal("append prefix", e)
	}
	bad := bytes.Clone(saved)
	bad[len(bad)-1] ^= 1
	scratch := bytes.Repeat([]byte{0x7f}, len(msg)+len(prefix))
	if _, e = a.Open(scratch[:len(prefix)], nonce, bad, aad); e == nil {
		t.Fatal("tampered input")
	}
	// On failure the destination's capacity may have been overwritten.
	// Do not assert an implementation-specific byte pattern or reuse its content.
}

func TestExplicitNonceStorage(t *testing.T) {
	a, e := cipher.NewGCM(newBlock(t))
	if e != nil {
		t.Fatal(e)
	}
	checkStorage(t, a)
}
