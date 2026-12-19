package issuance

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"testing"
	"time"
)

var at = time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)
var errName = errors.New("request name not admitted")
var errCRL = errors.New("revocation evidence not admitted")

func key(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
func authority(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	k := key(t)
	c := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Fixture issuer"}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), BasicConstraintsValid: true, IsCA: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign, SubjectKeyId: []byte{1, 2, 3, 4}}
	der, err := x509.CreateCertificate(rand.Reader, c, c, &k.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	c, err = x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c, k
}
func request(t *testing.T, names ...string) *x509.CertificateRequest {
	t.Helper()
	k := key(t)
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: pkix.Name{CommonName: "Untrusted requested subject"}, DNSNames: names}, k)
	if err != nil {
		t.Fatal(err)
	}
	r, err := x509.ParseCertificateRequest(der)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// tag::admit-request[]
func admitRequest(r *x509.CertificateRequest, name string) error {
	if err := r.CheckSignature(); err != nil {
		return err
	}
	if len(r.DNSNames) != 1 || r.DNSNames[0] != name ||
		len(r.EmailAddresses) != 0 || len(r.IPAddresses) != 0 ||
		len(r.URIs) != 0 {
		return errName
	}
	return nil
}

// end::admit-request[]

func issue(t *testing.T, ca *x509.Certificate, k *ecdsa.PrivateKey, r *x509.CertificateRequest, serial int64) *x509.Certificate {
	t.Helper()
	if err := admitRequest(r, "service.test"); err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(serial), DNSNames: []string{"service.test"}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, r.PublicKey, k)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func TestProofOfPossessionAndAdmission(t *testing.T) {
	ca, k := authority(t)
	good := request(t, "service.test")
	bad := request(t, "other.test")
	for _, extra := range []*x509.CertificateRequest{request(t), request(t, "service.test", "other.test")} {
		if err := admitRequest(extra, "service.test"); !errors.Is(err, errName) {
			t.Fatal(err)
		}
	}
	if err := bad.CheckSignature(); err != nil {
		t.Fatal(err)
	}
	if err := admitRequest(bad, "service.test"); !errors.Is(err, errName) {
		t.Fatal(err)
	}
	damaged := *good
	damaged.Signature = bytes.Clone(good.Signature)
	damaged.Signature[len(damaged.Signature)-1] ^= 1
	if err := admitRequest(&damaged, "service.test"); err == nil {
		t.Fatal("damaged signature admitted")
	}
	c := issue(t, ca, k, good, 2)
	if c.Subject.CommonName != "" || len(c.DNSNames) != 1 || c.DNSNames[0] != "service.test" {
		t.Fatal("untrusted fields copied")
	}
	pub, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok || !pub.Equal(good.PublicKey) {
		t.Fatal("key mismatch")
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	if _, err := c.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: at, DNSName: "service.test"}); err != nil {
		t.Fatal(err)
	}
}
func list(t *testing.T, ca *x509.Certificate, k *ecdsa.PrivateKey, from, to time.Time, serial int64) *x509.RevocationList {
	t.Helper()
	tmpl := &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: from, NextUpdate: to, RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: big.NewInt(serial), RevocationTime: from}}}
	der, err := x509.CreateRevocationList(rand.Reader, tmpl, ca, k)
	if err != nil {
		t.Fatal(err)
	}
	r, err := x509.ParseRevocationList(der)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// This fixture assumes an authenticated issuer and a complete direct CRL
// already selected for its scope. It is not a general revocation validator.
// tag::direct-list[]
func directList(r *x509.RevocationList, issuer *x509.Certificate,
	serial *big.Int, now time.Time) (bool, error) {
	if !bytes.Equal(r.RawIssuer, issuer.RawSubject) ||
		now.Before(r.ThisUpdate) || !now.Before(r.NextUpdate) {
		return false, errCRL
	}
	if err := r.CheckSignatureFrom(issuer); err != nil {
		return false, err
	}
	for _, entry := range r.RevokedCertificateEntries {
		if entry.SerialNumber.Cmp(serial) == 0 {
			return true, nil
		}
	}
	return false, nil
}

// end::direct-list[]

func TestRevocationIsSeparateFromPathVerification(t *testing.T) {
	ca, k := authority(t)
	req := request(t, "service.test")
	leaf := issue(t, ca, k, req, 2)
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	r := list(t, ca, k, at.Add(-time.Minute), at.Add(time.Minute), 2)
	if revoked, err := directList(r, ca, leaf.SerialNumber, at); err != nil || !revoked {
		t.Fatal(revoked, err)
	}
	if revoked, err := directList(r, ca, big.NewInt(3), at); err != nil || revoked {
		t.Fatal(revoked, err)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: at, DNSName: "service.test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := directList(r, ca, leaf.SerialNumber, r.NextUpdate); !errors.Is(err, errCRL) {
		t.Fatal(err)
	}
	if _, err := directList(r, ca, leaf.SerialNumber, r.ThisUpdate.Add(-time.Second)); !errors.Is(err, errCRL) {
		t.Fatal(err)
	}
	other, _ := authority(t)
	if _, err := directList(r, other, leaf.SerialNumber, at); err == nil {
		t.Fatal("other issuer key admitted")
	}
	damaged := *r
	damaged.Signature = bytes.Clone(r.Signature)
	damaged.Signature[len(damaged.Signature)-1] ^= 1
	if _, err := directList(&damaged, ca, leaf.SerialNumber, at); err == nil {
		t.Fatal("damaged list admitted")
	}
}
