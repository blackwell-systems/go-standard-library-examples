package main

import (
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::constraint[]
// below accepts a chain if all names of its leaf end in suffix.
func below(suffix string) func([]*x509.Certificate) error {
	return func(chain []*x509.Certificate) error {
		leaf := chain[0]
		if len(leaf.DNSNames) == 0 || len(leaf.IPAddresses) != 0 ||
			len(leaf.EmailAddresses) != 0 || len(leaf.URIs) != 0 {
			return errors.New("only DNS names are allowed")
		}
		for _, name := range leaf.DNSNames {
			if !strings.HasSuffix(strings.ToLower(name), suffix) {
				return fmt.Errorf("%q is outside %s", name, suffix)
			}
		}
		return nil
	}
}

// end::constraint[]

func verify(leaf *ca.Identity, roots *x509.CertPool) error {
	_, err := leaf.Cert.Verify(x509.VerifyOptions{
		Roots: roots, CurrentTime: ca.Now,
		DNSName: leaf.Cert.DNSNames[0],
	})
	return err
}

func run(w io.Writer) error {
	partner, err := ca.Issue(ca.Authority("partner"), nil)
	if err != nil {
		return err
	}
	api, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "api.partner.test"), partner)
	if err != nil {
		return err
	}
	bank, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "bank.test"), partner)
	if err != nil {
		return err
	}
	// tag::pool-policy[]
	roots := x509.NewCertPool()
	roots.AddCertWithConstraint(partner.Cert, below(".partner.test"))
	fmt.Fprintf(w, "api.partner.test: %T\n", verify(api, roots))
	fmt.Fprintf(w, "bank.test:        %T\n", verify(bank, roots))

	mistake := x509.NewCertPool()
	mistake.AddCert(partner.Cert)
	mistake.AddCertWithConstraint(partner.Cert, below(".partner.test"))
	fmt.Fprintf(w, "bank.test, root added before: %T\n",
		verify(bank, mistake))
	fmt.Fprintln(w, "pools are equal:", roots.Equal(mistake))
	// end::pool-policy[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
