package main

import (
	"bytes"
	"crypto"
	"crypto/sha256"
	"crypto/sha512"
	"encoding"
	"fmt"
	"hash"
	"testing"
)

func TestSHA2Vectors(t *testing.T) {
	// RFC 6234 SHA-2 abc vectors; SHA-512/t values independently
	// cross-checked with Python hashlib/OpenSSL for this input.
	cases := []struct {
		new  func() hash.Hash
		want string
	}{
		{sha256.New224, "23097d223405d8228642a477bda255b32aadbce4bda0b3f7e36c9da7"},
		{sha256.New, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
		{sha512.New384, "cb00753f45a35e8bb5a03d699ac65007272c32ab0eded1631a8b605a43ff5bed8086072ba1e7cc2358baeca134c825a7"},
		{sha512.New, "ddaf35a193617abacc417349ae20413112e6fa4e89a97ea20a9eeee64b55d39a2192992a274fc1a836ba3c23a3feebbd454d4423643ce80e2a9ac94fa54ca49f"},
		{sha512.New512_224, "4634270f707b6a54daae7530460842e20e37ed265ceee9a43e8924aa"},
		{sha512.New512_256, "53048e2681941ef99b2e29b76b4c7dabe4c2d0c634fc6d46e0e2f13107e7af23"},
	}
	for _, c := range cases {
		h := c.new()
		for _, b := range []byte("abc") {
			h.Write([]byte{b})
		}
		if got := fmt.Sprintf("%x", h.Sum(nil)); got != c.want {
			t.Fatalf("vector size %d: %s", h.Size(), got)
		}
		before := h.Sum(nil)
		got := h.Sum([]byte("id:"))
		if string(got[:3]) != "id:" || !bytes.Equal(got[3:], before) {
			t.Fatal("append")
		}
		h.Reset()
		h.Write([]byte("abc"))
		if !bytes.Equal(h.Sum(nil), before) {
			t.Fatal("reset")
		}
	}
}

func TestOneShotAndRegistry(t *testing.T) {
	p := []byte("abc")
	a, b := sha256.Sum224(p), sha256.Sum256(p)
	c, d := sha512.Sum384(p), sha512.Sum512(p)
	e, f := sha512.Sum512_224(p), sha512.Sum512_256(p)
	cases := []struct {
		id   crypto.Hash
		want []byte
	}{
		{crypto.SHA224, a[:]}, {crypto.SHA256, b[:]}, {crypto.SHA384, c[:]}, {crypto.SHA512, d[:]}, {crypto.SHA512_224, e[:]}, {crypto.SHA512_256, f[:]},
	}
	for _, c := range cases {
		if !c.id.Available() || c.id.Size() != len(c.want) {
			t.Fatal("availability or size")
		}
		h := c.id.New()
		h.Write(p)
		if !bytes.Equal(h.Sum(nil), c.want) {
			t.Fatal("registry digest")
		}
	}
	if bytes.Equal(d[:32], f[:]) {
		t.Fatal("SHA512/256 is a distinct algorithm for this vector")
	}
}

func TestRestore(t *testing.T) {
	for _, newHash := range []func() hash.Hash{sha256.New, sha512.New512_256} {
		h := newHash()
		h.Write([]byte("prefix"))
		state, err := h.(encoding.BinaryMarshaler).MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		other := newHash()
		if err := other.(encoding.BinaryUnmarshaler).UnmarshalBinary(state); err != nil {
			t.Fatal(err)
		}
		h.Write([]byte("suffix"))
		other.Write([]byte("suffix"))
		if !bytes.Equal(h.Sum(nil), other.Sum(nil)) {
			t.Fatal("state continuation")
		}
	}
}
