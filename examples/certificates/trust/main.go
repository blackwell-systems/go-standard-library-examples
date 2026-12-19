package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"math/big"
	"time"
)

var at = time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)

type credential struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func issue(serial int64, ca bool, parent *credential, name string, usage x509.ExtKeyUsage) credential {
	k, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		panic(e)
	}
	t := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), BasicConstraintsValid: true, IsCA: ca, KeyUsage: x509.KeyUsageDigitalSignature}
	if ca {
		t.KeyUsage |= x509.KeyUsageCertSign | x509.KeyUsageCRLSign
	} else {
		t.DNSNames = []string{name}
		t.ExtKeyUsage = []x509.ExtKeyUsage{usage}
	}
	if parent == nil {
		parent = &credential{t, k}
	}
	p, e := x509.CreateCertificate(rand.Reader, t, parent.cert, &k.PublicKey, parent.key)
	if e != nil {
		panic(e)
	}
	c, e := x509.ParseCertificate(p)
	if e != nil {
		panic(e)
	}
	return credential{c, k}
}
func pool(cs ...credential) *x509.CertPool {
	p := x509.NewCertPool()
	for _, c := range cs {
		p.AddCert(c.cert)
	}
	return p
}
func chain() (credential, credential, credential) {
	root := issue(1, true, nil, "root", 0)
	inter := issue(2, true, &root, "issuer", 0)
	leaf := issue(3, false, &inter, "service.test", x509.ExtKeyUsageServerAuth)
	return root, inter, leaf
}

// tag::verify[]
func verifyPeer(leaf *x509.Certificate,
	roots, intermediates *x509.CertPool, now time.Time,
) ([][]*x509.Certificate, error) {
	if roots == nil {
		return nil, errors.New("explicit roots required")
	}
	return leaf.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		DNSName:       "service.test",
		CurrentTime:   now,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
}

// end::verify[]
func main() {
	root, inter, leaf := chain()
	paths, e := verifyPeer(leaf.cert, pool(root), pool(inter), at)
	if e != nil {
		panic(e)
	}
	fmt.Println("verified path length:", len(paths[0]))
	_, e = verifyPeer(leaf.cert, pool(root), pool(), at)
	fmt.Println("missing intermediate rejected:", e != nil)
}
