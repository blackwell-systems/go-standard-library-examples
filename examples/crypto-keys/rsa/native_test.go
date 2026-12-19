//go:build go1.27

package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	_ "crypto/sha512"
	"testing"
)

func TestExplicitMGF(t *testing.T) {
	k := key(t)
	opts := &rsa.OAEPOptions{Hash: crypto.SHA256, MGFHash: crypto.SHA512, Label: []byte("fixture")}
	ct, e := rsa.EncryptOAEPWithOptions(rand.Reader, &k.PublicKey, []byte("record"), opts)
	if e != nil {
		t.Fatal(e)
	}
	var dec crypto.Decrypter = k
	got, e := dec.Decrypt(rand.Reader, ct, opts)
	if e != nil || string(got) != "record" {
		t.Fatal(e)
	}
	wrong := *opts
	wrong.MGFHash = 0
	if _, e = dec.Decrypt(rand.Reader, ct, &wrong); e == nil {
		t.Fatal("wrong MGF")
	}
}
