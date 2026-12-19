package main

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func TestRFC8032(t *testing.T) {
	// RFC 8032 section 7.1 test 1. Public test-only seed.
	seed, _ := hex.DecodeString("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	wantPub, _ := hex.DecodeString("d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a")
	wantSig, _ := hex.DecodeString("e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e065224901555fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b")
	k := ed25519.NewKeyFromSeed(seed)
	pub := k.Public().(ed25519.PublicKey)
	if !bytes.Equal(k.Seed(), seed) || !bytes.Equal(pub, wantPub) || !bytes.Equal(ed25519.Sign(k, nil), wantSig) || !ed25519.Verify(pub, nil, wantSig) {
		t.Fatal("vector")
	}
}

func TestOptions(t *testing.T) {
	pub, priv, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	msg := []byte("oak")
	digest := sha512.Sum512(msg)
	var signer crypto.Signer = priv
	for _, c := range []struct {
		m []byte
		o *ed25519.Options
	}{{msg, &ed25519.Options{}}, {msg, &ed25519.Options{Context: "record"}}, {digest[:], &ed25519.Options{Hash: crypto.SHA512, Context: "record"}}} {
		sig, e := signer.Sign(nil, c.m, c.o)
		if e != nil || ed25519.VerifyWithOptions(pub, c.m, sig, c.o) != nil {
			t.Fatal("options", e)
		}
		changed := bytes.Clone(c.m)
		changed[0] ^= 1
		if ed25519.VerifyWithOptions(pub, changed, sig, c.o) == nil {
			t.Fatal("changed message")
		}
	}
	o := &ed25519.Options{Hash: crypto.SHA512}
	if _, e := signer.Sign(nil, msg, o); e == nil {
		t.Fatal("prehash length")
	}
	sig, e := signer.Sign(nil, msg, &ed25519.Options{Context: "one"})
	if e != nil {
		t.Fatal(e)
	}
	if ed25519.VerifyWithOptions(pub, msg, sig, &ed25519.Options{Context: "two"}) == nil {
		t.Fatal("context mismatch")
	}
}
