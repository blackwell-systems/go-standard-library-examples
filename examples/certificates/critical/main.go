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

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	// tag::critical[]
	for _, critical := range []bool{false, true} {
		tmpl := ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test")
		tmpl.ExtraExtensions = []pkix.Extension{{
			Id:       asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 32473, 2},
			Critical: critical,
			Value:    asn1.NullBytes,
		}}
		leaf, err := ca.Issue(tmpl, root)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "critical %t, unhandled %v\n",
			critical, leaf.Cert.UnhandledCriticalExtensions)
		fmt.Fprintln(w, "  signature:",
			leaf.Cert.CheckSignatureFrom(root.Cert))
		_, err = leaf.Cert.Verify(x509.VerifyOptions{
			Roots: ca.Pool(root), CurrentTime: ca.Now,
			DNSName: "service.test"})
		fmt.Fprintln(w, "  path:     ", err)
	}
	// end::critical[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
