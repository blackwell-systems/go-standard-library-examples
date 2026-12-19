//go:build go1.27

package provider

import (
	"crypto/fips140"
	"crypto/mldsa"
	"crypto/rand"
	"os"
	"strings"
	"testing"
)

func TestModuleAvailability(t *testing.T) {
	p := mldsa.MLDSA65()
	version := fips140.Version()
	t.Log("module version", version)
	if want := os.Getenv("BOOK_EXPECT_FIPS_VERSION"); want != "" && want != version {
		t.Fatal("unexpected module version", version, want)
	}
	if version == "v1.0.0" {
		k, err := mldsa.GenerateKey(p)
		if k != nil || err == nil || !strings.Contains(err.Error(), "unavailable") {
			t.Fatal("expected unavailable generation", err)
		}
		k, err = mldsa.NewPrivateKey(p, make([]byte, 32))
		if k != nil || err == nil || !strings.Contains(err.Error(), "unavailable") {
			t.Fatal("expected unavailable import", err)
		}
		pub, err := mldsa.NewPublicKey(p, make([]byte, p.PublicKeySize()))
		if pub != nil || err == nil || !strings.Contains(err.Error(), "unavailable") {
			t.Fatal("expected unavailable public import", err)
		}
		return
	}
	k, err := mldsa.GenerateKey(p)
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("module availability")
	sig, err := k.Sign(rand.Reader, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = mldsa.Verify(k.PublicKey(), msg, sig, nil); err != nil {
		t.Fatal(err)
	}
}
