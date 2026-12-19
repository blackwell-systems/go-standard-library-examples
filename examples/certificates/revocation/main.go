package main

import (
	"bytes"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"slices"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::direct-list[]
var errList = errors.New("revocation list not usable")

// revoked reports whether a complete list from issuer names serial.
func revoked(list *x509.RevocationList, issuer *x509.Certificate,
	serial *big.Int, now time.Time) (bool, error) {
	if err := list.CheckSignatureFrom(issuer); err != nil {
		return false, err
	}
	if !bytes.Equal(list.RawIssuer, issuer.RawSubject) ||
		now.Before(list.ThisUpdate) || !now.Before(list.NextUpdate) ||
		critical(list.Extensions) {
		return false, errList
	}
	for _, entry := range list.RevokedCertificateEntries {
		if critical(entry.Extensions) {
			return false, errList
		}
		if entry.SerialNumber.Cmp(serial) == 0 {
			return true, nil
		}
	}
	return false, nil
}

func critical(extensions []pkix.Extension) bool {
	return slices.ContainsFunc(extensions,
		func(e pkix.Extension) bool { return e.Critical })
}

// end::direct-list[]

// tag::create-list[]
func createList(issuer *ca.Identity, serial *big.Int,
	extra ...pkix.Extension) (*x509.RevocationList, error) {
	der, err := x509.CreateRevocationList(rand.Reader,
		&x509.RevocationList{
			Number:     big.NewInt(1),
			ThisUpdate: ca.Now.Add(-time.Minute),
			NextUpdate: ca.Now.Add(time.Hour),
			RevokedCertificateEntries: []x509.RevocationListEntry{{
				SerialNumber:   serial,
				RevocationTime: ca.Now.Add(-time.Minute),
				ReasonCode:     1, // key compromise
			}},
			ExtraExtensions: extra,
		}, issuer.Cert, issuer.Key)
	if err != nil {
		return nil, err
	}
	return x509.ParseRevocationList(der)
}

// end::create-list[]

func run(w io.Writer) error {
	root, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return err
	}
	impostor, err := ca.Issue(ca.Authority("intermediate"), nil)
	if err != nil {
		return err
	}
	list, err := createList(inter, leaf.Cert.SerialNumber)
	if err != nil {
		return err
	}
	forged, err := createList(impostor, big.NewInt(1))
	if err != nil {
		return err
	}
	delta, err := createList(inter, big.NewInt(1), pkix.Extension{
		Id: asn1.ObjectIdentifier{2, 5, 29, 27}, Critical: true,
		Value: []byte{0x02, 0x01, 0x01},
	})
	if err != nil {
		return err
	}
	// tag::list-use[]
	paths, err := leaf.Cert.Verify(x509.VerifyOptions{
		Roots:         ca.Pool(root),
		Intermediates: ca.Pool(inter),
		DNSName:       "service.test",
		CurrentTime:   ca.Now,
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "path accepted, length", len(paths[0]))
	serial, issuer := leaf.Cert.SerialNumber, paths[0][1]
	for _, c := range []struct {
		name   string
		list   *x509.RevocationList
		serial *big.Int
		now    time.Time
	}{
		{"this certificate", list, serial, ca.Now},
		{"another serial number", list, big.NewInt(99), ca.Now},
		{"after NextUpdate", list, serial, ca.Now.Add(2 * time.Hour)},
		{"signed by an impostor", forged, serial, ca.Now},
		{"delta list", delta, serial, ca.Now},
	} {
		yes, err := revoked(c.list, issuer, c.serial, c.now)
		fmt.Fprintf(w, "%s: %t, %v\n", c.name, yes, err)
	}
	// end::list-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
