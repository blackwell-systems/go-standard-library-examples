//go:build go1.24

package main

import (
	"bytes"
	"crypto/sha3"
	"fmt"
	"io"
	"testing"
)

func TestKnownAnswers(t *testing.T) {
	// Independently cross-checked against Python hashlib/OpenSSL.
	p := []byte("abc")
	d := sha3.Sum256(p)
	if fmt.Sprintf("%x", d) != "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532" {
		t.Fatal("SHA3-256")
	}
	if fmt.Sprintf("%x", sha3.SumSHAKE128(p, 32)) != "5881092dd818bf5cf8a3ddb793fbcba74097d5c526a6d35f97b83351940f2cc8" {
		t.Fatal("SHAKE128")
	}
	var zero sha3.SHA3
	zero.Write(p)
	if !bytes.Equal(zero.Sum(nil), d[:]) {
		t.Fatal("zero SHA3")
	}
	var shake sha3.SHAKE
	shake.Write(p)
	out := make([]byte, 32)
	if _, e := io.ReadFull(&shake, out); e != nil || !bytes.Equal(out, sha3.SumSHAKE256(p, 32)) {
		t.Fatal("zero SHAKE", e)
	}
}

func TestContinuationAndCustomization(t *testing.T) {
	p := []byte("abc")
	x := sha3.NewSHAKE128()
	x.Write(p)
	first := make([]byte, 7)
	if _, e := io.ReadFull(x, first); e != nil {
		t.Fatal(e)
	}
	state, e := x.MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	y := sha3.NewSHAKE128()
	if e = y.UnmarshalBinary(state); e != nil {
		t.Fatal(e)
	}
	a, b := make([]byte, 25), make([]byte, 25)
	if _, e = io.ReadFull(x, a); e != nil {
		t.Fatal(e)
	}
	if _, e = io.ReadFull(y, b); e != nil || !bytes.Equal(a, b) {
		t.Fatal("restore", e)
	}
	if !bytes.Equal(append(first, a...), sha3.SumSHAKE128(p, 32)) {
		t.Fatal("output continuation")
	}
	c := sha3.NewCSHAKE128(nil, nil)
	c.Write(p)
	out := make([]byte, 32)
	if _, e = io.ReadFull(c, out); e != nil || !bytes.Equal(out, sha3.SumSHAKE128(p, 32)) {
		t.Fatal("empty customization", e)
	}
}

func TestWriteAfterRead(t *testing.T) {
	x := sha3.NewSHAKE128()
	x.Write([]byte("abc"))
	if _, e := x.Read(make([]byte, 1)); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if recover() == nil {
			t.Error("write after read accepted")
		}
	}()
	x.Write([]byte("suffix"))
}
