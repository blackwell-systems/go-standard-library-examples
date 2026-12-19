package main

import (
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	// tag::permitted[]
	tmpl := ca.Authority("department")
	tmpl.PermittedDNSDomains = []string{"dept.test"}
	tmpl.PermittedDNSDomainsCritical = true
	department, err := ca.Issue(tmpl, root)
	if err != nil {
		return err
	}
	mixed := ca.Leaf(x509.ExtKeyUsageServerAuth,
		"www.dept.test", "shop.test")
	address := ca.Leaf(x509.ExtKeyUsageServerAuth, "www.dept.test")
	address.IPAddresses = []net.IP{net.IPv4(192, 0, 2, 1)}

	for _, tmpl := range []*x509.Certificate{mixed, address} {
		leaf, err := ca.Issue(tmpl, department)
		if err != nil {
			return err
		}
		fmt.Fprintln(w, leaf.Cert.DNSNames, leaf.Cert.IPAddresses)
		fmt.Fprintln(w, "  name check:",
			leaf.Cert.VerifyHostname("www.dept.test"))
		fmt.Fprintln(w, "  signature: ",
			leaf.Cert.CheckSignatureFrom(department.Cert))
		fmt.Fprintln(w, "  path:      ", path(leaf, root, department))
	}
	// end::permitted[]
	return nil
}

func path(leaf, root, inter *ca.Identity) string {
	_, err := leaf.Cert.Verify(x509.VerifyOptions{
		Roots: ca.Pool(root), Intermediates: ca.Pool(inter),
		CurrentTime: ca.Now, DNSName: "www.dept.test",
	})
	invalid, ok := errors.AsType[x509.CertificateInvalidError](err)
	if ok && invalid.Reason == x509.CANotAuthorizedForThisName {
		return invalid.Detail
	}
	return fmt.Sprint(err)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
