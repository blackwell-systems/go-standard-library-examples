package main

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
	"testing"
)

func key(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	if e = k.Validate(); e != nil {
		t.Fatal(e)
	}
	return k
}
func TestPSS(t *testing.T) {
	k := key(t)
	msg := []byte("record")
	h := sha256.Sum256(msg)
	sig, e := signRecord(k, msg)
	if e != nil {
		t.Fatal(e)
	}
	opts := &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA256}
	if len(sig) != k.Size() || rsa.VerifyPSS(&k.PublicKey, crypto.SHA256, h[:], sig, opts) != nil {
		t.Fatal("PSS")
	}
	bad := sha256.Sum256([]byte("changed"))
	if rsa.VerifyPSS(&k.PublicKey, crypto.SHA256, bad[:], sig, opts) == nil {
		t.Fatal("changed digest")
	}
	if rsa.VerifyPSS(&k.PublicKey, crypto.SHA256, h[:], sig, &rsa.PSSOptions{SaltLength: 20}) == nil {
		t.Fatal("salt policy")
	}
	if _, e = k.Sign(rand.Reader, h[:], opts); e != nil {
		t.Fatal(e)
	}
}
func TestOAEPBoundaries(t *testing.T) {
	k := key(t)
	limit := k.Size() - 2*sha256.Size - 2
	msg := bytes.Repeat([]byte{1}, limit)
	label := []byte("fixture")
	ct, e := rsa.EncryptOAEP(sha256.New(), rand.Reader, &k.PublicKey, msg, label)
	if e != nil {
		t.Fatal(e)
	}
	got, e := rsa.DecryptOAEP(sha256.New(), nil, k, ct, label)
	if e != nil || !bytes.Equal(got, msg) {
		t.Fatal(e)
	}
	if _, e = rsa.EncryptOAEP(sha256.New(), rand.Reader, &k.PublicKey, append(msg, 1), label); !errors.Is(e, rsa.ErrMessageTooLong) {
		t.Fatal(e)
	}
	for _, bad := range [][]byte{ct[:len(ct)-1], make([]byte, len(ct))} {
		if _, e = rsa.DecryptOAEP(sha256.New(), nil, k, bad, label); e == nil {
			t.Fatal("malformed ciphertext")
		}
	}
	if _, e = rsa.DecryptOAEP(sha256.New(), nil, k, ct, []byte("other")); e == nil {
		t.Fatal("wrong label")
	}
}
func TestInteroperabilitySignature(t *testing.T) {
	k := key(t)
	h := sha256.Sum256([]byte("record"))
	sig, e := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h[:])
	if e != nil {
		t.Fatal(e)
	}
	if rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, h[:], sig) != nil {
		t.Fatal("signature")
	}
	if rsa.VerifyPSS(&k.PublicKey, crypto.SHA256, h[:], sig, nil) == nil {
		t.Fatal("algorithm confusion")
	}
}
