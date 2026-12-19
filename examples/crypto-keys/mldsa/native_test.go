//go:build go1.27

package mldsafixture

import (
	"bytes"
	"crypto"
	"crypto/mldsa"
	"crypto/rand"
	"testing"
)

// tag::verify[]
func verify(pub *mldsa.PublicKey, msg, sig []byte) error {
	opts := &mldsa.Options{Context: "fixture-purpose"}
	return mldsa.Verify(pub, msg, sig, opts)
}

// end::verify[]
func TestParameterSets(t *testing.T) {
	for _, params := range []mldsa.Parameters{mldsa.MLDSA44(), mldsa.MLDSA65(), mldsa.MLDSA87()} {
		t.Run(params.String(), func(t *testing.T) {
			k, e := mldsa.GenerateKey(params)
			if e != nil {
				t.Fatal(e)
			}
			pub := k.PublicKey()
			msg := []byte("record")
			opts := &mldsa.Options{Context: "fixture-purpose"}
			sig, e := k.Sign(rand.Reader, msg, opts)
			if e != nil || verify(pub, msg, sig) != nil || len(sig) != params.SignatureSize() || len(pub.Bytes()) != params.PublicKeySize() || pub.Parameters() != params {
				t.Fatal("signature", e)
			}
			if verify(pub, []byte("changed"), sig) == nil || mldsa.Verify(pub, msg, sig, &mldsa.Options{Context: "different"}) == nil || verify(pub, msg, sig[:len(sig)-1]) == nil {
				t.Fatal("invalid signature")
			}
		})
	}
}
func TestRepresentationAndDeterminism(t *testing.T) {
	params := mldsa.MLDSA65()
	k, e := mldsa.GenerateKey(params)
	if e != nil {
		t.Fatal(e)
	}
	seed := k.Bytes()
	if len(seed) != mldsa.PrivateKeySize {
		t.Fatal("seed size")
	}
	other, e := mldsa.NewPrivateKey(params, seed)
	if e != nil || !other.Equal(k) {
		t.Fatal(e)
	}
	pub, e := mldsa.NewPublicKey(params, k.PublicKey().Bytes())
	if e != nil || !pub.Equal(k.PublicKey()) {
		t.Fatal(e)
	}
	msg := []byte("record")
	a, e := k.SignDeterministic(msg, nil)
	if e != nil {
		t.Fatal(e)
	}
	b, e := other.SignDeterministic(msg, nil)
	if e != nil || !bytes.Equal(a, b) || mldsa.Verify(pub, msg, a, nil) != nil {
		t.Fatal("deterministic signature", e)
	}
	if _, e = k.Sign(rand.Reader, msg, crypto.SHA256); e == nil {
		t.Fatal("unsupported options")
	}
	if _, e = mldsa.NewPrivateKey(params, seed[:len(seed)-1]); e == nil {
		t.Fatal("seed length")
	}
	if _, e = mldsa.NewPublicKey(params, pub.Bytes()[:1]); e == nil {
		t.Fatal("public length")
	}
}
