package main

import (
	"errors"
	"fmt"
	"io"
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

func run(w io.Writer) error {
	// tag::endpoint-use[]
	for _, s := range []string{
		"192.0.2.9:443",
		"[::ffff:192.0.2.9]:443",
		"[fe80::1%eth0]:443",
		"[fe80::1%eth1]:443",
		"192.0.2.9:0",
	} {
		key, err := endpointKey(netip.MustParseAddrPort(s))
		if err != nil {
			fmt.Fprintf(w, "%s: %v\n", s, err)
			continue
		}
		fmt.Fprintf(w, "%s -> %s\n", s, key)
	}
	// end::endpoint-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
