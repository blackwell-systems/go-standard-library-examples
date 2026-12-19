package main

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"testing"
	"time"
)

func TestChainAndSignature(t *testing.T) {
	root, inter, leaf := chain()
	paths, e := verifyPeer(leaf.cert, pool(root), pool(inter), "service.test", at)
	if e != nil || len(paths) != 1 || len(paths[0]) != 3 || !paths[0][0].Equal(leaf.cert) || !paths[0][2].Equal(root.cert) {
		t.Fatal(e)
	}
	if e = leaf.cert.CheckSignatureFrom(inter.cert); e != nil {
		t.Fatal(e)
	}
	if _, e = verifyPeer(leaf.cert, nil, pool(inter), "service.test", at); e == nil {
		t.Fatal("nil roots admitted")
	}
	if _, e = verifyPeer(leaf.cert, pool(root), pool(inter), "", at); e == nil {
		t.Fatal("empty name admitted")
	}
	var unknown x509.UnknownAuthorityError
	if _, e = verifyPeer(leaf.cert, pool(), pool(inter), "service.test", at); !errors.As(e, &unknown) {
		t.Fatal(e)
	}
	if _, e = verifyPeer(leaf.cert, pool(root), pool(), "service.test", at); !errors.As(e, &unknown) {
		t.Fatal(e)
	}
}
func TestNameTimeUsage(t *testing.T) {
	root, inter, leaf := chain()
	opt := x509.VerifyOptions{Roots: pool(root), Intermediates: pool(inter), DNSName: "wrong.test", CurrentTime: at}
	var host x509.HostnameError
	if _, e := leaf.cert.Verify(opt); !errors.As(e, &host) {
		t.Fatal(e)
	}
	opt.DNSName = "service.test"
	opt.CurrentTime = at.Add(2 * time.Hour)
	var invalid x509.CertificateInvalidError
	if _, e := leaf.cert.Verify(opt); !errors.As(e, &invalid) || invalid.Reason != x509.Expired {
		t.Fatal(e)
	}
	opt.CurrentTime = at
	opt.KeyUsages = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	if _, e := leaf.cert.Verify(opt); !errors.As(e, &invalid) || invalid.Reason != x509.IncompatibleUsage {
		t.Fatal(e)
	}
}
func TestCertificateAndPoolAdmission(t *testing.T) {
	root, inter, leaf := chain()
	if _, e := x509.ParseCertificate(append(append([]byte(nil), leaf.cert.Raw...), 0)); e == nil {
		t.Fatal("trailing data")
	}
	p := append(append([]byte(nil), leaf.cert.Raw...), inter.cert.Raw...)
	cs, e := x509.ParseCertificates(p)
	if e != nil || len(cs) != 2 {
		t.Fatal(e)
	}
	valid := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: root.cert.Raw})
	bad := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1}})
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(append(valid, bad...)) {
		t.Fatal("one valid cert")
	}
	if _, e := verifyPeer(leaf.cert, roots, pool(inter), "service.test", at); e != nil {
		t.Fatal(e)
	}
	if x509.NewCertPool().AppendCertsFromPEM(bad) {
		t.Fatal("invalid cert accepted")
	}
}
func TestCSRAndRevocationBoundary(t *testing.T) {
	root, inter, leaf := chain()
	csr, e := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: "requested"}, DNSNames: []string{"other.test"}}, leaf.key)
	if e != nil {
		t.Fatal(e)
	}
	request, e := x509.ParseCertificateRequest(csr)
	if e != nil || request.CheckSignature() != nil || request.DNSNames[0] != "other.test" {
		t.Fatal(e)
	}
	der, e := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: at.Add(-time.Minute), NextUpdate: at.Add(time.Minute), RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: leaf.cert.SerialNumber, RevocationTime: at.Add(-time.Second)}}}, inter.cert, inter.key)
	if e != nil {
		t.Fatal(e)
	}
	rl, e := x509.ParseRevocationList(der)
	if e != nil || rl.CheckSignatureFrom(inter.cert) != nil || rl.CheckSignatureFrom(root.cert) == nil {
		t.Fatal(e)
	}
	if !rl.ThisUpdate.Before(at) || !rl.NextUpdate.After(at) || rl.RevokedCertificateEntries[0].SerialNumber.Cmp(leaf.cert.SerialNumber) != 0 {
		t.Fatal("CRL control")
	}
	if _, e = verifyPeer(leaf.cert, pool(root), pool(inter), "service.test", at); e != nil {
		t.Fatal("Verify does not consult CRL", e)
	}
}
