package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::admit-request[]
var errRequest = errors.New("request differs from the approval")

// admitRequest returns the key of a request for one approved name.
func admitRequest(der []byte, name string) (*ecdsa.PublicKey, error) {
	if len(der) > 4096 {
		return nil, errRequest
	}
	req, err := x509.ParseCertificateRequest(der)
	if err != nil {
		return nil, err
	}
	if err := req.CheckSignature(); err != nil {
		return nil, err
	}
	key, ok := req.PublicKey.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil, errRequest
	}
	if len(req.DNSNames) != 1 || req.DNSNames[0] != name ||
		len(req.EmailAddresses) != 0 || len(req.IPAddresses) != 0 ||
		len(req.URIs) != 0 {
		return nil, errRequest
	}
	return key, nil
}

// end::admit-request[]

// tag::create-request[]
func createRequest(
	key *ecdsa.PrivateKey, names ...string,
) ([]byte, error) {
	return x509.CreateCertificateRequest(rand.Reader,
		&x509.CertificateRequest{DNSNames: names}, key)
}

// end::create-request[]

func run(w io.Writer) error {
	authority, err := ca.Issue(ca.Authority("issuer"), nil)
	if err != nil {
		return err
	}
	applicant, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	good, err := createRequest(applicant, "service.test")
	if err != nil {
		return err
	}
	other, err := createRequest(applicant, "payment.test")
	if err != nil {
		return err
	}
	two, err := createRequest(applicant, "service.test", "payment.test")
	if err != nil {
		return err
	}
	// tag::request-use[]
	// Both names have twelve characters, so the request still parses.
	altered := bytes.Replace(other,
		[]byte("payment.test"), []byte("service.test"), 1)
	for _, c := range []struct {
		name string
		der  []byte
	}{
		{"service.test", good},
		{"payment.test", other},
		{"both names", two},
		{"altered after signing", altered},
	} {
		_, err := admitRequest(c.der, "service.test")
		fmt.Fprintf(w, "%s: %v\n", c.name, err)
	}
	// end::request-use[]

	// tag::issue-request[]
	key, err := admitRequest(good, "service.test")
	if err != nil {
		return err
	}
	der, err := x509.CreateCertificate(rand.Reader,
		ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test"),
		authority.Cert, key, authority.Key)
	if err != nil {
		return err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "issued for", cert.DNSNames,
		"with the applicant's key:",
		applicant.PublicKey.Equal(cert.PublicKey))
	// end::issue-request[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
