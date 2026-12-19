package representation

import (
	"bytes"
	"errors"
	"net/netip"
	"net/url"
	"testing"
)

func TestTextAndBinaryReceiverState(t *testing.T) {
	// These are pinned implementation observations, not an interface-wide
	// promise about unmarshaling failure or receiver state.
	addr := netip.MustParseAddr("192.0.2.9")
	if err := addr.UnmarshalText([]byte("not an address")); err == nil || addr.IsValid() {
		t.Fatal("text error did not invalidate receiver", err)
	}
	endpoint := netip.MustParseAddrPort("192.0.2.9:443")
	want := endpoint
	if err := endpoint.UnmarshalBinary([]byte{1}); err == nil || endpoint != want {
		t.Fatal("short binary error changed receiver", err)
	}
	if err := endpoint.UnmarshalText([]byte("not an endpoint")); err == nil || endpoint.IsValid() {
		t.Fatal("text error did not invalidate receiver", err)
	}
	prefix := netip.MustParsePrefix("192.0.2.9/24")
	if err := prefix.UnmarshalBinary([]byte{192, 0, 2, 9, 33}); err != nil || prefix.IsValid() || prefix.Bits() != -1 {
		t.Fatal("expected parsed but invalid prefix width", err)
	}
}

// tag::prefix-admission[]
func admitPrefix(wire []byte) (netip.Prefix, error) {
	var p netip.Prefix
	if err := p.UnmarshalBinary(wire); err != nil {
		return netip.Prefix{}, err
	}
	if !p.IsValid() {
		return netip.Prefix{}, errors.New("invalid prefix")
	}
	return p.Masked(), nil
}

// end::prefix-admission[]

func TestPrefixAdmission(t *testing.T) {
	p, err := admitPrefix([]byte{192, 0, 2, 9, 24})
	if err != nil || p != netip.MustParsePrefix("192.0.2.0/24") {
		t.Fatal(p, err)
	}
	for _, wire := range [][]byte{nil, {192, 0, 2, 9, 33}} {
		if p, err := admitPrefix(wire); err == nil || p.IsValid() {
			t.Fatal("invalid prefix admitted", p, err)
		}
	}
}

func TestURLBinaryAndErrors(t *testing.T) {
	u, err := url.Parse("https://api.example.test/a%2Fb?#part")
	if err != nil || !u.ForceQuery || u.RequestURI() != "/a%2Fb?" {
		t.Fatal("query marker", err)
	}
	b, err := u.MarshalBinary()
	if err != nil || !bytes.Equal(b, []byte(u.String())) {
		t.Fatal("binary URL", err)
	}
	var got url.URL
	if err = got.UnmarshalBinary(b); err != nil || got.String() != u.String() {
		t.Fatal("binary round trip", err)
	}
	before := got.String()
	err = got.UnmarshalBinary([]byte("https://api.example.test/%zz"))
	var parse *url.Error
	var escape url.EscapeError
	if !errors.As(err, &parse) || !errors.As(err, &escape) || got.String() != before {
		t.Fatal("typed parse error or receiver state", err)
	}
	_, err = url.Parse("https://bad|host.test/")
	var host url.InvalidHostError
	if !errors.As(err, &parse) || !errors.As(err, &host) {
		t.Fatal("host error", err)
	}
}
