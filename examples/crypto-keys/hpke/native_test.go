//go:build go1.27

package hpkefixture

import (
	"bytes"
	"crypto/ecdh"
	"crypto/hpke"
	"testing"
)

// tag::single[]
func seal(pub hpke.PublicKey, msg []byte) ([]byte, error) {
	return hpke.Seal(pub, hpke.HKDFSHA256(), hpke.AES128GCM(),
		[]byte("fixture-purpose"), msg)
}

// end::single[]
func TestSingleUse(t *testing.T) {
	for _, kem := range []hpke.KEM{hpke.DHKEM(ecdh.P256()), hpke.MLKEM768X25519()} {
		k, e := kem.GenerateKey()
		if e != nil {
			t.Fatal(e)
		}
		pub, e := kem.NewPublicKey(k.PublicKey().Bytes())
		if e != nil {
			t.Fatal(e)
		}
		serialized, e := k.Bytes()
		if e != nil {
			t.Fatal(e)
		}
		restored, e := kem.NewPrivateKey(serialized)
		if e != nil {
			t.Fatal(e)
		}
		msg := []byte("record")
		ct, e := seal(pub, msg)
		if e != nil {
			t.Fatal(e)
		}
		p, e := hpke.Open(restored, hpke.HKDFSHA256(), hpke.AES128GCM(), []byte("fixture-purpose"), ct)
		if e != nil || !bytes.Equal(p, msg) {
			t.Fatal("open", e)
		}
		if _, e = hpke.Open(restored, hpke.HKDFSHA256(), hpke.AES128GCM(), []byte("other"), ct); e == nil {
			t.Fatal("wrong info")
		}
		if _, e = hpke.Open(restored, hpke.HKDFSHA256(), hpke.AES128GCM(), []byte("fixture-purpose"), ct[:1]); e == nil {
			t.Fatal("short ciphertext")
		}
	}
	if _, e := hpke.NewKEM(0); e == nil {
		t.Fatal("unknown KEM")
	}
	if _, e := hpke.NewKDF(0); e == nil {
		t.Fatal("unknown KDF")
	}
	if _, e := hpke.NewAEAD(0); e == nil {
		t.Fatal("unknown AEAD")
	}
}
func TestOrderedContexts(t *testing.T) {
	k, e := hpke.DHKEM(ecdh.P256()).GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	kdf, aead := hpke.HKDFSHA256(), hpke.AES128GCM()
	info := []byte("fixture")
	enc, s, e := hpke.NewSender(k.PublicKey(), kdf, aead, info)
	if e != nil {
		t.Fatal(e)
	}
	r, e := hpke.NewRecipient(enc, k, kdf, aead, info)
	if e != nil {
		t.Fatal(e)
	}
	a, e := s.Seal([]byte("one"), []byte("first"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := s.Seal([]byte("two"), []byte("second"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = r.Open([]byte("two"), b); e == nil {
		t.Fatal("out of order")
	}
	if _, e = r.Open([]byte("wrong"), a); e == nil {
		t.Fatal("wrong AAD")
	}
	p, e := r.Open([]byte("one"), a)
	if e != nil || string(p) != "first" {
		t.Fatal("first after failure", e)
	}
	if _, e = r.Open([]byte("one"), a); e == nil {
		t.Fatal("replay at second position")
	}
	p, e = r.Open([]byte("two"), b)
	if e != nil || string(p) != "second" {
		t.Fatal("second", e)
	}
	x, e := s.Export("fixture-export", 32)
	if e != nil {
		t.Fatal(e)
	}
	y, e := r.Export("fixture-export", 32)
	if e != nil || !bytes.Equal(x, y) {
		t.Fatal("export", e)
	}
	if _, e = s.Export("fixture-export", 65536); e == nil {
		t.Fatal("length")
	}
}
func TestExportOnly(t *testing.T) {
	k, e := hpke.DHKEM(ecdh.P256()).GenerateKey()
	if e != nil {
		t.Fatal(e)
	}
	kdf, aead := hpke.HKDFSHA256(), hpke.ExportOnly()
	enc, s, e := hpke.NewSender(k.PublicKey(), kdf, aead, nil)
	if e != nil {
		t.Fatal(e)
	}
	r, e := hpke.NewRecipient(enc, k, kdf, aead, nil)
	if e != nil {
		t.Fatal(e)
	}
	x, e := s.Export("fixture", 16)
	if e != nil {
		t.Fatal(e)
	}
	y, e := r.Export("fixture", 16)
	if e != nil || !bytes.Equal(x, y) {
		t.Fatal("export", e)
	}
	if _, e = s.Seal(nil, []byte("record")); e == nil {
		t.Fatal("export-only seal")
	}
	if _, e = r.Open(nil, nil); e == nil {
		t.Fatal("export-only open")
	}
}
