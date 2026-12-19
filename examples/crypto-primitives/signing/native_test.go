//go:build go1.27

package signing

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"testing"
)

type digestSigner struct {
	key   *ecdsa.PrivateKey
	calls int
	input []byte
}

func (s *digestSigner) Public() crypto.PublicKey { return s.key.Public() }
func (s *digestSigner) Sign(r io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	s.calls++
	s.input = bytes.Clone(digest)
	return s.key.Sign(r, digest, opts)
}

type messageSigner struct {
	key               *ecdsa.PrivateKey
	messages, digests int
	input             []byte
}

func (s *messageSigner) Public() crypto.PublicKey { return s.key.Public() }
func (s *messageSigner) Sign(io.Reader, []byte, crypto.SignerOpts) ([]byte, error) {
	s.digests++
	return nil, errors.New("prehashed operation unavailable")
}
func (s *messageSigner) SignMessage(r io.Reader, msg []byte, opts crypto.SignerOpts) ([]byte, error) {
	s.messages++
	s.input = bytes.Clone(msg)
	if opts == nil || opts.HashFunc() != crypto.SHA256 {
		return nil, errors.New("fixture scheme mismatch")
	}
	d := sha256.Sum256(msg)
	return s.key.Sign(r, d[:], opts)
}

var _ crypto.Signer = (*digestSigner)(nil)
var _ crypto.MessageSigner = (*messageSigner)(nil)

func key(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	return k
}

// tag::dispatch[]
func signRecord(s crypto.Signer, record []byte) ([]byte, error) {
	return crypto.SignMessage(s, rand.Reader, record, crypto.SHA256)
}

// end::dispatch[]

func TestDispatch(t *testing.T) {
	msg := []byte("synthetic record")
	d := sha256.Sum256(msg)
	k := key(t)
	legacy := &digestSigner{key: k}
	direct := &messageSigner{key: k}
	for _, s := range []crypto.Signer{legacy, direct} {
		sig, e := signRecord(s, msg)
		if e != nil || !ecdsa.VerifyASN1(&k.PublicKey, d[:], sig) {
			t.Fatal("signature", e)
		}
	}
	if legacy.calls != 1 || !bytes.Equal(legacy.input, d[:]) {
		t.Fatal("fallback digest")
	}
	if direct.messages != 1 || direct.digests != 0 || !bytes.Equal(direct.input, msg) {
		t.Fatal("interface upgrade")
	}
}
func TestUnavailableHashStopsBeforeSigning(t *testing.T) {
	s := &digestSigner{key: key(t)}
	if crypto.MLDSAMu.Available() {
		t.Fatal("sentinel unexpectedly available")
	}
	sig, e := crypto.SignMessage(s, rand.Reader, []byte("fixture"), crypto.MLDSAMu)
	if e == nil || sig != nil || s.calls != 0 {
		t.Fatal("unavailable hash reached signer", e)
	}
}
