//go:build go1.27

package main

import (
	"bytes"
	"net/netip"
	"testing"
)

func TestNativeAppendRepresentations(t *testing.T) {
	for _, v := range []interface {
		AppendText([]byte) ([]byte, error)
		MarshalText() ([]byte, error)
		AppendBinary([]byte) ([]byte, error)
		MarshalBinary() ([]byte, error)
	}{netip.MustParseAddr("fe80::1%scope"), netip.MustParseAddrPort("192.0.2.9:258"), netip.MustParsePrefix("192.0.2.9/24")} {
		text, e := v.MarshalText()
		if e != nil {
			t.Fatal(e)
		}
		b, e := v.AppendText([]byte("id:"))
		if e != nil || !bytes.Equal(b, append([]byte("id:"), text...)) {
			t.Fatal("text prefix", e)
		}
		raw, e := v.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		b, e = v.AppendBinary([]byte{1, 2})
		if e != nil || !bytes.Equal(b, append([]byte{1, 2}, raw...)) {
			t.Fatal("binary prefix", e)
		}
	}
}
