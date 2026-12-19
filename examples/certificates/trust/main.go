package main

import (
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::verify[]
func verifyPeer(leaf *x509.Certificate,
	roots, intermediates *x509.CertPool, name string, now time.Time,
) ([][]*x509.Certificate, error) {
	if roots == nil || name == "" {
		return nil, errors.New("roots and name required")
	}
	return leaf.Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		DNSName:       name,
		CurrentTime:   now,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
}

// end::verify[]

// tag::reason[]
func reason(err error) string {
	if e, ok := errors.AsType[x509.HostnameError](err); ok {
		return "not valid for " + e.Host
	}
	if _, ok := errors.AsType[x509.UnknownAuthorityError](err); ok {
		return "no path to a trusted root"
	}
	if e, ok := errors.AsType[x509.CertificateInvalidError](err); ok {
		switch e.Reason {
		case x509.Expired:
			return "outside the validity period"
		case x509.IncompatibleUsage:
			return "issued for another purpose"
		}
	}
	return "rejected"
}

// end::reason[]

func run(w io.Writer) error {
	root, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return err
	}
	user, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageClientAuth, "service.test"), inter)
	if err != nil {
		return err
	}
	// tag::verify-use[]
	trusted, helper := ca.Pool(root), ca.Pool(inter)
	tomorrow := ca.Now.Add(24 * time.Hour)
	for _, c := range []struct {
		change string
		leaf   *ca.Identity
		inter  *x509.CertPool
		name   string
		now    time.Time
	}{
		{"none", leaf, helper, "service.test", ca.Now},
		{"no intermediate", leaf, nil, "service.test", ca.Now},
		{"other name", leaf, helper, "other.test", ca.Now},
		{"next day", leaf, helper, "service.test", tomorrow},
		{"client certificate", user, helper, "service.test", ca.Now},
	} {
		paths, err := verifyPeer(c.leaf.Cert, trusted, c.inter,
			c.name, c.now)
		if err != nil {
			fmt.Fprintf(w, "%s: %s\n", c.change, reason(err))
			continue
		}
		fmt.Fprintf(w, "%s: %d path, %d certificates\n",
			c.change, len(paths), len(paths[0]))
	}
	// end::verify-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
