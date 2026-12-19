//go:build go1.24

package ech

import (
	"bytes"
	"crypto/tls"
	"errors"
	"testing"
)

func TestECHAccepted(t *testing.T) {
	c, s, single, key := configs(t, inner)
	s.EncryptedClientHelloKeys = []tls.EncryptedClientHelloKey{{Config: single, PrivateKey: key}}
	state, err, serverErr := pair(t, c, s)
	if err != nil || serverErr != nil || !state.HandshakeComplete || !state.ECHAccepted || len(state.VerifiedChains) == 0 {
		t.Fatal("ECH acceptance", err, serverErr)
	}
}

func TestECHRetryList(t *testing.T) {
	c, s, _, _ := configs(t, outer)
	list, single, key := config(t, 2)
	s.EncryptedClientHelloKeys = []tls.EncryptedClientHelloKey{{Config: single, PrivateKey: key, SendAsRetry: true}}
	state, err, _ := pair(t, c, s)
	var rejection *tls.ECHRejectionError
	if !errors.As(err, &rejection) || state.HandshakeComplete || !bytes.Equal(rejection.RetryConfigList, list) {
		t.Fatal("expected authenticated retry list", err)
	}
}
