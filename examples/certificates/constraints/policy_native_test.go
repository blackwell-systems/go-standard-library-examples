//go:build go1.27

package constraints

import (
	"bytes"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"testing"
)

func TestCertificatePolicySelection(t *testing.T) {
	p, e := x509.ParseOID("1.3.6.1.4.1.32473.1")
	if e != nil {
		t.Fatal(e)
	}
	q, e := x509.ParseOID("1.3.6.1.4.1.32473.2")
	if e != nil {
		t.Fatal(e)
	}
	r := root(t, 40, "policy root")
	for _, explicit := range []bool{false, true} {
		name := "implicit-policy"
		if explicit {
			name = "explicit-policy"
		}
		t.Run(name, func(t *testing.T) {
			it := template(41, "policy CA", true)
			it.Policies = []x509.OID{p}
			if explicit {
				// requireExplicitPolicy [0] 0, in a policyConstraints SEQUENCE.
				it.ExtraExtensions = []pkix.Extension{{
					Id: asn1.ObjectIdentifier{2, 5, 29, 36}, Critical: true,
					Value: []byte{0x30, 0x03, 0x80, 0x01, 0x00},
				}}
			}
			inter := issue(t, it, key(t), r)
			if inter.cert.RequireExplicitPolicyZero != explicit {
				t.Fatal("explicit policy constraint not encoded as expected")
			}
			tm := leafTemplate(42, "service.allowed.test")
			tm.Policies = []x509.OID{p}
			l := issue(t, tm, key(t), inter)
			if len(l.cert.Policies) != 1 || !l.cert.Policies[0].Equal(p) {
				t.Fatal("policy not encoded")
			}
			o := options(pool(r), inter)
			o.CertificatePolicies = []x509.OID{p}
			if _, e := l.cert.Verify(o); e != nil {
				t.Fatal(e)
			}
			// The requested set is not an unconditional allowlist.
			o.CertificatePolicies = []x509.OID{q}
			if _, e := l.cert.Verify(o); (e != nil) != explicit {
				t.Fatalf("mismatch with explicit=%t: %v", explicit, e)
			}
			o.CertificatePolicies = nil
			if _, e := l.cert.Verify(o); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestOIDNativeAppend(t *testing.T) {
	o, e := x509.OIDFromASN1OID(asn1.ObjectIdentifier{2, 5, 29, 32})
	if e != nil {
		t.Fatal(e)
	}
	text, e := o.AppendText([]byte("oid:"))
	if e != nil || string(text) != "oid:2.5.29.32" {
		t.Fatal(e)
	}
	bin, e := o.AppendBinary([]byte{1, 2})
	if e != nil || !bytes.Equal(bin, []byte{1, 2, 0x55, 0x1d, 0x20}) {
		t.Fatal(e)
	}
	if _, e = x509.OIDFromASN1OID(asn1.ObjectIdentifier{2, -1}); e == nil {
		t.Fatal("negative component")
	}
}
