package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"net"
	"testing"
)

func TestRejectedRequests(t *testing.T) {
	p256, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"service.test"}
	for name, c := range map[string]struct {
		tmpl x509.CertificateRequest
		key  any
	}{
		"no name":   {x509.CertificateRequest{}, p256},
		"email":     {x509.CertificateRequest{DNSNames: names, EmailAddresses: []string{"a@b.test"}}, p256},
		"address":   {x509.CertificateRequest{DNSNames: names, IPAddresses: []net.IP{{192, 0, 2, 1}}}, p256},
		"other key": {x509.CertificateRequest{DNSNames: names}, ed},
		"curve":     {x509.CertificateRequest{DNSNames: names}, p384},
	} {
		der, err := x509.CreateCertificateRequest(rand.Reader, &c.tmpl, c.key)
		if err != nil {
			t.Fatal(name, err)
		}
		if key, err := admitRequest(der, "service.test"); key != nil || err == nil {
			t.Fatal(name, "admitted")
		}
	}
	good, err := createRequest(p256, "service.test")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{nil, append(bytes.Clone(good), 0), make([]byte, 4097)} {
		if key, err := admitRequest(bad, "service.test"); key != nil || err == nil {
			t.Fatal("malformed request admitted")
		}
	}
}
