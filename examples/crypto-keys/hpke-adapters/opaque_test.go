package adapters

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"testing"
)

// opaqueDH deliberately offers operations but no private-key export method.
type opaqueDH struct {
	key   *ecdh.PrivateKey
	calls int
}

func (o *opaqueDH) Curve() ecdh.Curve          { return o.key.Curve() }
func (o *opaqueDH) PublicKey() *ecdh.PublicKey { return o.key.PublicKey() }
func (o *opaqueDH) ECDH(peer *ecdh.PublicKey) ([]byte, error) {
	o.calls++
	return o.key.ECDH(peer)
}

func TestOpaqueAgreement(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o := &opaqueDH{key: key}
	got, err := o.ECDH(peer.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	want, err := peer.ECDH(o.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) || o.calls != 1 {
		t.Fatal("agreement or operation count")
	}
	if _, ok := any(o).(interface{ Bytes() []byte }); ok {
		t.Fatal("unexpected export method")
	}
}
