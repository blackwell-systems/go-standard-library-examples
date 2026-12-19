package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
)

// tag::endpoint-key[]
func endpointKey(p netip.AddrPort) (netip.AddrPort, error) {
	if !p.IsValid() || p.Port() == 0 {
		return netip.AddrPort{}, errors.New("invalid service endpoint")
	}
	// This application's identity merges mapped and native IPv4.
	// Preserve the zone of a scoped IPv6 address.
	if p.Addr().Is4In6() && p.Addr().Zone() != "" {
		return netip.AddrPort{}, errors.New("ambiguous mapped zone")
	}
	return netip.AddrPortFrom(p.Addr().Unmap(), p.Port()), nil
}

// end::endpoint-key[]

// tag::prefix-key[]
func prefixKey(p netip.Prefix) (netip.Prefix, error) {
	if !p.IsValid() {
		return netip.Prefix{}, errors.New("invalid prefix")
	}
	return p.Masked(), nil
}

// end::prefix-key[]
func run(w io.Writer) error {
	a := net.ParseIP("192.0.2.9")
	b := a.To4()
	b[3] = 10
	p := netip.MustParseAddrPort("[::ffff:192.0.2.9]:443")
	q, e := endpointKey(p)
	if e != nil {
		return e
	}
	n, e := prefixKey(netip.MustParsePrefix("192.0.2.9/24"))
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "legacy-alias=%s\nendpoint=%s\nprefix=%s\n", a, q, n)
	return e
}
func main() {
	if e := run(os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
