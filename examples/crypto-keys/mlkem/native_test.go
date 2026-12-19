//go:build go1.27

package mlkemfixture

import (
	"bytes"
	"crypto"
	"crypto/mlkem"
	"testing"
)

// tag::exchange[]
func exchange(dk *mlkem.DecapsulationKey768) (bool, error) {
	ek := dk.EncapsulationKey()
	secret, ciphertext := ek.Encapsulate()
	recovered, err := dk.Decapsulate(ciphertext)
	if err != nil {
		return false, err
	}
	return bytes.Equal(secret, recovered), nil
}

// end::exchange[]
func TestExchangeAndRepresentation(t *testing.T) {
	dk, e := mlkem.GenerateKey768()
	if e != nil {
		t.Fatal(e)
	}
	ok, e := exchange(dk)
	if e != nil || !ok {
		t.Fatal("exchange", e)
	}
	seed := dk.Bytes()
	if len(seed) != mlkem.SeedSize {
		t.Fatal("seed size")
	}
	copyKey, e := mlkem.NewDecapsulationKey768(seed)
	if e != nil {
		t.Fatal(e)
	}
	pub := dk.EncapsulationKey().Bytes()
	if len(pub) != mlkem.EncapsulationKeySize768 {
		t.Fatal("public size")
	}
	ek, e := mlkem.NewEncapsulationKey768(pub)
	if e != nil {
		t.Fatal(e)
	}
	secret, ct := ek.Encapsulate()
	var dec crypto.Decapsulator = copyKey
	got, e := dec.Decapsulate(ct)
	if e != nil || len(secret) != mlkem.SharedKeySize || len(ct) != mlkem.CiphertextSize768 || !bytes.Equal(got, secret) {
		t.Fatal("representation", e)
	}
	if _, e = mlkem.NewDecapsulationKey768(seed[:len(seed)-1]); e == nil {
		t.Fatal("seed length")
	}
	if _, e = mlkem.NewEncapsulationKey768(pub[:len(pub)-1]); e == nil {
		t.Fatal("public length")
	}
}
func TestImplicitRejection(t *testing.T) {
	dk, e := mlkem.GenerateKey768()
	if e != nil {
		t.Fatal(e)
	}
	secret, ct := dk.EncapsulationKey().Encapsulate()
	if _, e = dk.Decapsulate(ct[:len(ct)-1]); e == nil {
		t.Fatal("wrong length")
	}
	altered := bytes.Clone(ct)
	altered[0] ^= 1
	got, e := dk.Decapsulate(altered)
	if e != nil || len(got) != mlkem.SharedKeySize || bytes.Equal(got, secret) {
		t.Fatal("implicit rejection", e)
	}
}
