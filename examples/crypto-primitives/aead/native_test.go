//go:build go1.24

package main

import (
	"bytes"
	"crypto/cipher"
	"testing"
)

func TestRandomNonceAdmission(t *testing.T) {
	a, e := newAEAD()
	if e != nil {
		t.Fatal(e)
	}
	other, e := newAEAD()
	if e != nil {
		t.Fatal(e)
	}
	p := []byte("oak")
	aad := []byte("record:v1")
	packet := a.Seal(nil, nil, p, aad)
	if a.NonceSize() != 0 || a.Overhead() != 28 || len(packet) != len(p)+28 {
		t.Fatal("format")
	}
	for i := 0; i < 2; i++ {
		got, e := admit(a, packet, aad)
		if e != nil || !bytes.Equal(got, p) {
			t.Fatal("admission", e)
		}
	}
	changed := bytes.Clone(packet)
	changed[len(changed)-1] ^= 1
	for _, c := range []struct {
		a      cipher.AEAD
		p, aad []byte
	}{{a, changed, aad}, {a, packet, []byte("wrong")}, {other, packet, aad}, {a, packet[:27], aad}, {a, make([]byte, limit+29), aad}, {a, packet, make([]byte, limit+1)}} {
		got, e := admit(c.a, c.p, c.aad)
		if e == nil || got != nil {
			t.Fatal("failure published")
		}
	}
}
