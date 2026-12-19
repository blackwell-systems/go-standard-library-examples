//go:build go1.27

package policy

import (
	"crypto"
	"crypto/fips140"
	"crypto/sha256"
	"testing"
)

// Native-only ordinary policy observation; no enforcement bypass.
func TestOrdinaryPolicy(t *testing.T) {
	if fips140.Enabled() || fips140.Enforced() {
		t.Fatal("ordinary policy required")
	}
	if fips140.Version() == "" {
		t.Fatal("module identity missing")
	}
}
func TestHashIdentifiers(t *testing.T) {
	if !crypto.SHA256.Available() || crypto.SHA256.Size() != sha256.Size {
		t.Fatal("linked SHA256")
	}
	if crypto.MLDSAMu.Available() {
		t.Fatal("message representative is not a linked hash")
	}
}
