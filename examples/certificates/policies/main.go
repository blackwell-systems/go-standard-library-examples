package main

import (
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::explicit[]
// policyConstraints encodes the field that this example needs.
type policyConstraints struct {
	RequireExplicitPolicy int `asn1:"optional,tag:0,default:-1"`
}

func requireExplicit() (pkix.Extension, error) {
	der, err := asn1.Marshal(policyConstraints{0})
	return pkix.Extension{
		Id:       asn1.ObjectIdentifier{2, 5, 29, 36},
		Critical: true,
		Value:    der,
	}, err
}

// end::explicit[]

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	low, err := x509.ParseOID("1.3.6.1.4.1.32473.10")
	if err != nil {
		return err
	}
	high, err := x509.ParseOID("1.3.6.1.4.1.32473.20")
	if err != nil {
		return err
	}
	explicit, err := requireExplicit()
	if err != nil {
		return err
	}
	for _, require := range []bool{false, true} {
		// tag::policies[]
		tmpl := ca.Authority("issuer")
		tmpl.Policies = []x509.OID{low}
		if require {
			tmpl.ExtraExtensions = []pkix.Extension{explicit}
		}
		issuer, err := ca.Issue(tmpl, root)
		if err != nil {
			return err
		}
		tmpl = ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test")
		tmpl.Policies = []x509.OID{low}
		leaf, err := ca.Issue(tmpl, issuer)
		if err != nil {
			return err
		}
		for _, wanted := range []x509.OID{low, high} {
			_, err = leaf.Cert.Verify(x509.VerifyOptions{
				Roots:               ca.Pool(root),
				Intermediates:       ca.Pool(issuer),
				DNSName:             "service.test",
				CurrentTime:         ca.Now,
				CertificatePolicies: []x509.OID{wanted},
			})
			fmt.Fprintf(w, "explicit %-5t wanted %v: accepted %t\n",
				issuer.Cert.RequireExplicitPolicyZero, wanted, err == nil)
		}
		// end::policies[]
	}

	// tag::old-field[]
	tmpl := ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test")
	tmpl.PolicyIdentifiers = []asn1.ObjectIdentifier{
		{1, 3, 6, 1, 4, 1, 32473, 10}}
	leaf, err := ca.Issue(tmpl, root)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "policies from PolicyIdentifiers:",
		len(leaf.Cert.Policies))
	// end::old-field[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
