package representation

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"math/big"
	"reflect"
	"testing"
	"time"
)

func der(t *testing.T, v any) []byte {
	t.Helper()
	p, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestRawExtentAndAlignment(t *testing.T) {
	var raw asn1.RawValue
	input := []byte{2, 1, 7, 2, 1, 8}
	rest, err := asn1.Unmarshal(input, &raw)
	if err != nil || raw.Class != asn1.ClassUniversal || raw.Tag != asn1.TagInteger || raw.IsCompound || !bytes.Equal(raw.Bytes, []byte{7}) || !bytes.Equal(raw.FullBytes, input[:3]) || !bytes.Equal(rest, input[3:]) {
		t.Fatal(raw, rest, err)
	}
	wire := der(t, struct{ ID int }{7})
	var record struct {
		Raw asn1.RawContent
		ID  int
	}
	if rest, err = asn1.Unmarshal(wire, &record); err != nil || len(rest) != 0 || record.ID != 7 || !bytes.Equal(record.Raw, wire) {
		t.Fatal(record, rest, err)
	}
	bits := asn1.BitString{Bytes: []byte{0xa0}, BitLength: 3}
	if bits.At(3) != 0 || !bytes.Equal(bits.RightAlign(), []byte{5}) {
		t.Fatal("bit extent/alignment")
	}
	aligned := asn1.BitString{Bytes: []byte{0xa0}, BitLength: 8}
	view := aligned.RightAlign()
	view[0] = 0
	if aligned.Bytes[0] != 0 {
		t.Fatal("expected pinned alias for byte-aligned bit string")
	}
	if !bytes.Equal(der(t, asn1.NullRawValue), asn1.NullBytes) {
		t.Fatal("NULL representation")
	}
}

func TestNameProjection(t *testing.T) {
	cn := pkix.AttributeTypeAndValue{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: "service"}
	org := pkix.AttributeTypeAndValue{Type: asn1.ObjectIdentifier{2, 5, 4, 10}, Value: "fixture"}
	grouped := pkix.RDNSequence{{cn, org}}
	separate := pkix.RDNSequence{{cn}, {org}}
	var a, b pkix.Name
	a.FillFromRDNSequence(&grouped)
	b.FillFromRDNSequence(&separate)
	if !reflect.DeepEqual(a, b) || bytes.Equal(der(t, grouped), der(t, separate)) {
		t.Fatal("projection did not collapse distinct grouping")
	}
	if bytes.Equal(der(t, a.ToRDNSequence()), der(t, grouped)) {
		t.Fatal("flattened grouping unexpectedly restored")
	}
	unknown := pkix.AttributeTypeAndValue{Type: asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 32473, 99}, Value: "fixture value"}
	var parsed pkix.Name
	rdns := pkix.RDNSequence{{cn}, {unknown}}
	parsed.FillFromRDNSequence(&rdns)
	if len(parsed.Names) != 2 || len(parsed.ToRDNSequence()) != 1 {
		t.Fatal("parsed Names must not supply marshaled attributes")
	}
	parsed.ExtraNames = []pkix.AttributeTypeAndValue{{Type: cn.Type, Value: "replacement"}, unknown}
	var round pkix.Name
	newRDN := parsed.ToRDNSequence()
	round.FillFromRDNSequence(&newRDN)
	if round.CommonName != "replacement" || len(round.Names) != 2 {
		t.Fatal("ExtraNames override failed")
	}
}

func certificate(t *testing.T, ca *x509.Certificate, caKey ed25519.PrivateKey, serial int64, isCA bool) (*x509.Certificate, ed25519.PrivateKey) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: "Fixture"}, NotBefore: at.Add(-time.Hour), NotAfter: at.Add(time.Hour), BasicConstraintsValid: true, IsCA: isCA, KeyUsage: x509.KeyUsageDigitalSignature}
	if isCA {
		tmpl.KeyUsage = x509.KeyUsageCertSign
		ca, caKey = tmpl, key
	} else {
		tmpl.DNSNames = []string{"service.test"}
		tmpl.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	p, err := x509.CreateCertificate(rand.Reader, tmpl, ca, pub, caKey)
	if err != nil {
		t.Fatal(err)
	}
	c, err := x509.ParseCertificate(p)
	if err != nil {
		t.Fatal(err)
	}
	return c, key
}

// tag::pool-policy[]
func policies(root *x509.Certificate) (*x509.CertPool, *x509.CertPool) {
	allow := x509.NewCertPool()
	allow.AddCert(root)
	deny := x509.NewCertPool()
	deny.AddCertWithConstraint(root, func([]*x509.Certificate) error {
		return errors.New("fixture policy rejects path")
	})
	return allow, deny
}

// end::pool-policy[]

func TestPoolEqualityIsNotPolicyEquality(t *testing.T) {
	root, key := certificate(t, nil, nil, 1, true)
	leaf, _ := certificate(t, root, key, 2, false)
	allow, deny := policies(root)
	if !allow.Equal(deny) {
		t.Fatal("pinned pool membership equality differs")
	}
	at := time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		pool *x509.CertPool
		ok   bool
	}{{allow, true}, {deny, false}, {deny.Clone(), false}} {
		paths, err := leaf.Verify(x509.VerifyOptions{Roots: tc.pool, CurrentTime: at, DNSName: "service.test"})
		if (err == nil) != tc.ok || (len(paths) > 0) != tc.ok {
			t.Fatal("verification policy outcome", err)
		}
	}
	extended := allow.Clone()
	other, _ := certificate(t, nil, nil, 3, true)
	extended.AddCert(other)
	if allow.Equal(extended) || !allow.Equal(deny) {
		t.Fatal("pool membership copy not independent")
	}
}
