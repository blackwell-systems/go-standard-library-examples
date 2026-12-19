package main

import (
	"bytes"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

func TestUnusableLists(t *testing.T) {
	issuer, err := ca.Issue(ca.Authority("issuer"), nil)
	if err != nil {
		t.Fatal(err)
	}
	serial := big.NewInt(7)
	list, err := createList(issuer, serial)
	if err != nil {
		t.Fatal(err)
	}
	if yes, err := revoked(list, issuer.Cert, serial, list.ThisUpdate); !yes || err != nil {
		t.Fatal(yes, err)
	}
	for _, now := range []time.Time{list.ThisUpdate.Add(-time.Second), list.NextUpdate} {
		if yes, err := revoked(list, issuer.Cert, serial, now); yes || !errors.Is(err, errList) {
			t.Fatal(now, yes, err)
		}
	}
	damaged := *list
	damaged.Signature = bytes.Clone(list.Signature)
	damaged.Signature[len(damaged.Signature)-1] ^= 1
	if yes, err := revoked(&damaged, issuer.Cert, serial, ca.Now); yes || err == nil {
		t.Fatal(yes, err)
	}
	renamed := *issuer.Cert
	renamed.RawSubject = []byte{0x30, 0}
	if yes, err := revoked(list, &renamed, serial, ca.Now); yes || !errors.Is(err, errList) {
		t.Fatal(yes, err)
	}
	// An entry that names another issuer belongs to an indirect list.
	indirect := *list
	indirect.RevokedCertificateEntries = []x509.RevocationListEntry{{
		SerialNumber: serial,
		Extensions:   []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 29}, Critical: true}},
	}}
	if yes, err := revoked(&indirect, issuer.Cert, serial, ca.Now); yes || !errors.Is(err, errList) {
		t.Fatal(yes, err)
	}
}
