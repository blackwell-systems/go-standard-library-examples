//go:build go1.27

package adapters

import (
	"bytes"
	"crypto"
	"crypto/ecdh"
	"crypto/hpke"
	"crypto/mlkem"
	"crypto/rand"
	"encoding/hex"
	"testing"
)

var _ ecdh.KeyExchanger = (*opaqueDH)(nil)

type opaqueKEM struct {
	key   *mlkem.DecapsulationKey768
	calls int
}

func (o *opaqueKEM) Encapsulator() crypto.Encapsulator     { return o.key.EncapsulationKey() }
func (o *opaqueKEM) Decapsulate(ct []byte) ([]byte, error) { o.calls++; return o.key.Decapsulate(ct) }

var _ crypto.Decapsulator = (*opaqueKEM)(nil)

func checkExchange(t *testing.T, pub hpke.PublicKey, priv hpke.PrivateKey) {
	t.Helper()
	if !bytes.Equal(pub.Bytes(), priv.PublicKey().Bytes()) {
		t.Fatal("public encoding differs")
	}
	info := []byte("book example")
	aad := []byte("record header")
	enc, s, err := hpke.NewSender(pub, hpke.HKDFSHA256(), hpke.AES128GCM(), info)
	if err != nil {
		t.Fatal(err)
	}
	r, err := hpke.NewRecipient(enc, priv, hpke.HKDFSHA256(), hpke.AES128GCM(), info)
	if err != nil {
		t.Fatal(err)
	}
	ct, err := s.Seal(aad, []byte("record"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.Open(aad, ct)
	if err != nil || !bytes.Equal(got, []byte("record")) {
		t.Fatal("opening failed", err)
	}
	if b, err := priv.Bytes(); err == nil || b != nil {
		t.Fatal("opaque key exported")
	}
}

func TestOpaqueDHKEM(t *testing.T) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	o := &opaqueDH{key: k}
	pub, err := hpke.NewDHKEMPublicKey(o.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	priv, err := hpke.NewDHKEMPrivateKey(o)
	if err != nil {
		t.Fatal(err)
	}
	checkExchange(t, pub, priv)
	if o.calls != 1 {
		t.Fatal("unexpected DH call count", o.calls)
	}
}

func TestOpaqueHybrid(t *testing.T) {
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	m, err := mlkem.GenerateKey768()
	if err != nil {
		t.Fatal(err)
	}
	dh, kem := &opaqueDH{key: k}, &opaqueKEM{key: m}
	pub, err := hpke.NewHybridPublicKey(kem.Encapsulator(), dh.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	priv, err := hpke.NewHybridPrivateKey(kem, dh)
	if err != nil {
		t.Fatal(err)
	}
	checkExchange(t, pub, priv)
	if dh.calls != 1 || kem.calls != 1 {
		t.Fatal("unexpected operation counts", dh.calls, kem.calls)
	}
	wrong, err := ecdh.P384().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hpke.NewHybridPublicKey(kem.Encapsulator(), wrong.PublicKey()); err == nil {
		t.Fatal("mismatched public components accepted")
	}
	if _, err := hpke.NewHybridPrivateKey(kem, &opaqueDH{key: wrong}); err == nil {
		t.Fatal("mismatched private components accepted")
	}
}

func hx(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RFC 9180 Appendix A.1.1, base mode, public test-only material.
// The receiver is independently checked without generating a sender.
func TestRFC9180Recipient(t *testing.T) {
	kem := hpke.DHKEM(ecdh.X25519())
	ikm := hx(t, "6db9df30aa07dd42ee5e8181afdb977e538f5e1fec8a06223f33f7013e525037")
	sk := hx(t, "4612c550263fc8ad58375df3f557aac531d26850903e55a9f23f21d8534e8ac8")
	pk := hx(t, "3948cfe0ad1ddb695d780e59077195da6c56506b027329794ab02bca80815c4d")
	derived, err := kem.DeriveKeyPair(ikm)
	if err != nil {
		t.Fatal(err)
	}
	imported, err := kem.NewPrivateKey(sk)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []hpke.PrivateKey{derived, imported} {
		if !bytes.Equal(k.PublicKey().Bytes(), pk) {
			t.Fatal("published public key differs")
		}
		enc := hx(t, "37fda3567bdbd628e88668c3c8d7e97d1d1253b6d4ea6d44c150f741f1bf4431")
		info := hx(t, "4f6465206f6e2061204772656369616e2055726e")
		r, err := hpke.NewRecipient(enc, k, hpke.HKDFSHA256(), hpke.AES128GCM(), info)
		if err != nil {
			t.Fatal(err)
		}
		pt := hx(t, "4265617574792069732074727574682c20747275746820626561757479")
		cts := []string{
			"f938558b5d72f1a23810b4be2ab4f84331acc02fc97babc53a52ae8218a355a96d8770ac83d07bea87e13c512a",
			"af2d7e9ac9ae7e270f46ba1f975be53c09f8d875bdc8535458c2494e8a6eab251c03d0c22a56b8ca42c2063b84",
		}
		if _, err := r.Open([]byte("wrong"), hx(t, cts[0])); err == nil {
			t.Fatal("wrong AAD accepted")
		}
		for i, ct := range cts {
			aad := []byte{'C', 'o', 'u', 'n', 't', '-', byte('0' + i)}
			got, err := r.Open(aad, hx(t, ct))
			if err != nil || !bytes.Equal(got, pt) {
				t.Fatal("published plaintext differs", i, err)
			}
		}
		for _, v := range []struct{ context, want string }{
			{"", "3853fe2b4035195a573ffc53856e77058e15d9ea064de3e59f4961d0095250ee"},
			{"\x00", "2e8f0b54673c7029649d4eb9d5e33bf1872cf76d623ff164ac185da9e88c21a5"},
		} {
			got, err := r.Export(v.context, 32)
			if err != nil || !bytes.Equal(got, hx(t, v.want)) {
				t.Fatal("published export differs", err)
			}
		}
	}
}
