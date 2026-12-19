package main

import (
	"crypto/x509"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

func run(w io.Writer) error {
	// tag::authority-fields[]
	tmpl := ca.Authority("incomplete")
	tmpl.BasicConstraintsValid = false
	incomplete, err := ca.Issue(tmpl, nil)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "template IsCA:", tmpl.IsCA,
		"certificate IsCA:", incomplete.Cert.IsCA)

	leaf, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test"), incomplete)
	if err != nil {
		return err
	}
	err = leaf.Cert.CheckSignatureFrom(incomplete.Cert)
	fmt.Fprintf(w, "leaf issued, then checked: %T\n", err)
	// end::authority-fields[]
	return pathLength(w)
}

func pathLength(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	// tag::path-length[]
	tmpl := ca.Authority("limited")
	tmpl.MaxPathLenZero = true // with MaxPathLen 0: no further authority
	limited, err := ca.Issue(tmpl, root)
	if err != nil {
		return err
	}
	below, err := ca.Issue(ca.Authority("below"), limited)
	if err != nil {
		return err
	}
	for _, issuer := range []*ca.Identity{limited, below} {
		leaf, err := ca.Issue(
			ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test"), issuer)
		if err != nil {
			return err
		}
		_, err = leaf.Cert.Verify(x509.VerifyOptions{
			Roots:         ca.Pool(root),
			Intermediates: ca.Pool(limited, below),
			DNSName:       "service.test",
			CurrentTime:   ca.Now,
		})
		fmt.Fprintf(w, "leaf from %s: %v\n",
			issuer.Cert.Subject.CommonName, err)
	}
	// end::path-length[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
