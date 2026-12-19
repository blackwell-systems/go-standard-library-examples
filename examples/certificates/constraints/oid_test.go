package constraints

import (
	"bytes"
	"crypto/x509"
	"encoding/asn1"
	"testing"
)

func TestOIDRepresentation(t *testing.T) {
	o, e := x509.ParseOID("2.5.29.32")
	if e != nil {
		t.Fatal(e)
	}
	a, e := x509.OIDFromInts([]uint64{2, 5, 29, 32})
	if e != nil || !a.Equal(o) || !a.EqualASN1OID(asn1.ObjectIdentifier{2, 5, 29, 32}) {
		t.Fatal(e)
	}
	bin, e := o.MarshalBinary()
	if e != nil || !bytes.Equal(bin, []byte{0x55, 0x1d, 0x20}) {
		t.Fatal("OID contents", e)
	}
	der, e := asn1.Marshal(asn1.ObjectIdentifier{2, 5, 29, 32})
	if e != nil || !bytes.Equal(der, []byte{6, 3, 0x55, 0x1d, 0x20}) {
		t.Fatal("ASN.1 TLV", e)
	}
	var got x509.OID
	if e = got.UnmarshalBinary(bin); e != nil || !got.Equal(o) {
		t.Fatal(e)
	}
	bin[0] ^= 1
	if !got.Equal(o) {
		t.Fatal("input buffer aliased")
	}
	for _, b := range [][]byte{nil, {0x81}, {0x80, 0}} {
		if e = got.UnmarshalBinary(b); e == nil || !got.Equal(o) {
			t.Fatal("invalid binary state", e)
		}
	}
	for _, s := range []string{"3.1", "1.40", "1..2", "1.+2", "2.3."} {
		if e = got.UnmarshalText([]byte(s)); e == nil || !got.Equal(o) {
			t.Fatal("invalid text state", e)
		}
	}
	large, e := x509.ParseOID("2.184467440737095516160.7")
	if e != nil {
		t.Fatal(e)
	}
	text, e := large.MarshalText()
	if e != nil || string(text) != "2.184467440737095516160.7" {
		t.Fatal(e)
	}
	if e = got.UnmarshalText(text); e != nil || !got.Equal(large) {
		t.Fatal(e)
	}
}
