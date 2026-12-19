package main

import (
	"bytes"
	"net"
	"net/netip"
	"slices"
	"testing"
)

func TestLegacyRepresentation(t *testing.T) {
	a := net.ParseIP("192.0.2.9")
	b := a.To4()
	if len(a) != 16 || len(b) != 4 || bytes.Equal(a, b) || !a.Equal(b) {
		t.Fatal("representation vs identity")
	}
	b[3] = 10
	if a.String() != "192.0.2.10" {
		t.Fatal("expected alias in pinned implementation")
	}
	owned := bytes.Clone(a)
	owned[15] = 11
	if a.String() != "192.0.2.10" {
		t.Fatal("copy aliased")
	}
	v := net.IP{192, 0, 2, 9}
	expanded := v.To16()
	expanded[15] = 10
	if v[3] != 9 {
		t.Fatal("4 to 16 not independent")
	}
	if net.ParseIP("fe80::1%scope") != nil || net.ParseIP("not-an-ip") != nil {
		t.Fatal("legacy parse accepted invalid")
	}
	host, n, e := net.ParseCIDR("192.0.2.9/24")
	if e != nil || host.String() != "192.0.2.9" || n.String() != "192.0.2.0/24" || !n.Contains(host) {
		t.Fatal(e)
	}
	if ones, bits := (net.IPMask{255, 0, 255, 0}).Size(); ones != 0 || bits != 0 {
		t.Fatal("noncanonical mask")
	}
}
func TestEndpointIdentity(t *testing.T) {
	a := netip.MustParseAddr("192.0.2.9")
	m := netip.MustParseAddr("::ffff:192.0.2.9")
	if a == m || !m.Is4In6() || !m.Is6() || m.Unmap() != a {
		t.Fatal("mapped address")
	}
	k, e := endpointKey(netip.AddrPortFrom(m, 443))
	if e != nil || k != netip.AddrPortFrom(a, 443) {
		t.Fatal(e)
	}
	z := netip.MustParseAddr("fe80::1%scope-a")
	z2 := z.WithZone("scope-b")
	if z == z2 || z.WithZone("") != z2.WithZone("") {
		t.Fatal("zone identity")
	}
	k, e = endpointKey(netip.AddrPortFrom(z, 443))
	if e != nil || k.Addr() != z {
		t.Fatal("zone lost", e)
	}
	for _, bad := range []netip.AddrPort{{}, netip.AddrPortFrom(a, 0), netip.AddrPortFrom(m.WithZone("ambiguous"), 443)} {
		if _, e = endpointKey(bad); e == nil {
			t.Fatal("bad endpoint accepted")
		}
	}
	if (netip.Addr{}).IsValid() || !netip.IPv4Unspecified().IsValid() || !netip.IPv4Unspecified().IsUnspecified() {
		t.Fatal("invalid vs unspecified")
	}
	if p := netip.MustParseAddrPort("192.0.2.9:0"); !p.IsValid() {
		t.Fatal("port zero is syntactically valid")
	}
	if p := netip.MustParseAddr("10.0.0.1"); !p.IsPrivate() || !p.IsGlobalUnicast() {
		t.Fatal("classification")
	}
}
func TestHostPort(t *testing.T) {
	h, p, e := net.SplitHostPort(net.JoinHostPort("fe80::1%scope", "443"))
	if e != nil || h != "fe80::1%scope" || p != "443" {
		t.Fatal(e)
	}
	if _, _, e = net.SplitHostPort("2001:db8::1:443"); e == nil {
		t.Fatal("missing brackets")
	}
	if _, p, e = net.SplitHostPort("service.test:notnumeric"); e != nil || p != "notnumeric" {
		t.Fatal("split is not port validation", e)
	}
	if _, e = netip.ParseAddrPort("192.0.2.9:65536"); e == nil {
		t.Fatal("out of range port")
	}
}

// independent mask calculation, no library mask call in the oracle
func maskBytes(in []byte, bits int) []byte {
	out := bytes.Clone(in)
	for i := bits; i < len(out)*8; i++ {
		out[i/8] &= ^(byte(1) << uint(7-i%8))
	}
	return out
}
func TestPrefixMasks(t *testing.T) {
	for _, s := range []string{"192.0.2.129", "2001:db8:abcd:1234::9"} {
		a := netip.MustParseAddr(s)
		for n := 0; n <= a.BitLen(); n++ {
			p := netip.PrefixFrom(a, n)
			want, ok := netip.AddrFromSlice(maskBytes(a.AsSlice(), n))
			if !ok || p.Addr() != a || p.Masked().Addr() != want || !p.Contains(a) {
				t.Fatalf("mask %s/%d", s, n)
			}
			q, e := a.Prefix(n)
			if e != nil || q != p.Masked() {
				t.Fatal(e)
			}
		}
	}
	a := netip.MustParsePrefix("192.0.2.9/24")
	b := netip.MustParsePrefix("192.0.2.0/24")
	if a == b || a.Masked() != b || !a.Overlaps(b) {
		t.Fatal("prefix key")
	}
	if a.Contains(netip.MustParseAddr("::ffff:192.0.2.9")) || a.Overlaps(netip.MustParsePrefix("2001:db8::/32")) {
		t.Fatal("family boundary")
	}
	z := netip.MustParseAddr("fe80::1%scope")
	p := netip.PrefixFrom(z, 64)
	if p.Addr().Zone() != "" || p.Contains(z) || !p.Contains(z.WithZone("")) {
		t.Fatal("zone boundary")
	}
	if netip.PrefixFrom(netip.MustParseAddr("192.0.2.1"), 33).IsValid() {
		t.Fatal("invalid mask")
	}
	if netip.MustParseAddr("255.255.255.255").Next().IsValid() || netip.IPv4Unspecified().Prev().IsValid() {
		t.Fatal("endpoints")
	}
}
func TestBinaryOwnership(t *testing.T) {
	for _, a := range []netip.Addr{{}, netip.MustParseAddr("192.0.2.9"), netip.MustParseAddr("::ffff:192.0.2.9"), netip.MustParseAddr("fe80::1%scope")} {
		b, e := a.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		var v netip.Addr
		if e = v.UnmarshalBinary(b); e != nil || v != a {
			t.Fatal(e)
		}
		if len(b) > 0 {
			b[0] ^= 1
			if v != a {
				t.Fatal("alias")
			}
		}
	}
	p := netip.MustParseAddrPort("192.0.2.9:258")
	b, e := p.MarshalBinary()
	if e != nil || !bytes.Equal(b, []byte{192, 0, 2, 9, 2, 1}) {
		t.Fatal("pinned binary representation", e)
	}
	var q netip.AddrPort
	if e = q.UnmarshalBinary(b); e != nil || q != p {
		t.Fatal(e)
	}
	if e = q.UnmarshalBinary([]byte{1}); e == nil || q != p {
		t.Fatal("malformed state", e)
	}
	n := netip.MustParsePrefix("192.0.2.9/24")
	b, e = n.MarshalBinary()
	if e != nil {
		t.Fatal(e)
	}
	var got netip.Prefix
	if e = got.UnmarshalBinary(b); e != nil || got != n {
		t.Fatal(e)
	}
}

func TestBoundedIterationAndFamily(t *testing.T) {
	p := netip.MustParsePrefix("192.0.2.9/30").Masked()
	var got []string
	for a := p.Addr(); a.IsValid() && p.Contains(a) && len(got) < 4; a = a.Next() {
		got = append(got, a.String())
	}
	want := []string{"192.0.2.8", "192.0.2.9", "192.0.2.10", "192.0.2.11"}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	a := netip.MustParseAddr("192.0.2.9")
	if a.As4() != [4]byte{192, 0, 2, 9} {
		t.Fatal("four-byte conversion")
	}
	v := a.As16()
	if netip.AddrFrom16(v).Unmap() != a {
		t.Fatal("mapped sixteen bytes")
	}
	defer func() {
		if recover() == nil {
			t.Error("As4 did not panic for native IPv6")
		}
	}()
	_ = netip.MustParseAddr("2001:db8::1").As4()
}
