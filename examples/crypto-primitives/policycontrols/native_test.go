//go:build go1.27

package policycontrols

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/fips140"
	"crypto/rand"
	"os"
	"testing"
)

// Run in separate processes under explicit ordinary/on/only startup policies.
// No test mutates the process mode or suppresses enforcement.
func TestProviderPolicy(t *testing.T) {
	mode := os.Getenv("BOOK_CRYPTO_POLICY_EXPECT")
	if mode == "" {
		t.Skip("explicit isolated policy assignment required")
	}
	switch mode {
	case "off", "on", "only":
	default:
		t.Fatal("unknown expectation")
	}
	if fips140.Enabled() != (mode != "off") || fips140.Enforced() != (mode == "only") || fips140.Version() == "" {
		t.Fatal("effective policy differs from requested test")
	}
	key := make([]byte, 32)
	if _, e := rand.Read(key); e != nil {
		t.Fatal(e)
	}
	b, e := aes.NewCipher(key)
	if e != nil {
		t.Fatal(e)
	}
	for _, makeAEAD := range []func() (cipher.AEAD, error){
		func() (cipher.AEAD, error) { return cipher.NewGCM(b) },
		func() (cipher.AEAD, error) { return cipher.NewGCMWithNonceSize(b, 8) },
		func() (cipher.AEAD, error) { return cipher.NewGCMWithTagSize(b, 12) },
	} {
		a, e := makeAEAD()
		if mode == "only" {
			if e == nil || a != nil {
				t.Fatal("explicit nonce accepted")
			}
		} else if e != nil || a == nil {
			t.Fatal("ordinary compatibility", e)
		}
	}
	a, e := cipher.NewGCMWithRandomNonce(b)
	if e != nil || a.NonceSize() != 0 {
		t.Fatal("random nonce", e)
	}
}
