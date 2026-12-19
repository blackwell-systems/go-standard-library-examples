package main

import (
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
)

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

func run(w io.Writer) error {
	// tag::receivers[]
	addr := netip.MustParseAddr("192.0.2.9")
	err := addr.UnmarshalText([]byte("oak"))
	fmt.Fprintln(w, "Addr, text oak:", err != nil, addr)

	addr = netip.MustParseAddr("192.0.2.9")
	err = addr.UnmarshalText(nil)
	fmt.Fprintln(w, "Addr, no text:", err != nil, addr)

	port := netip.MustParseAddrPort("192.0.2.9:443")
	err = port.UnmarshalBinary([]byte{1})
	fmt.Fprintln(w, "AddrPort, one byte:", err != nil, port)

	prefix := netip.MustParsePrefix("192.0.2.0/24")
	err = prefix.UnmarshalBinary([]byte{192, 0, 2, 9, 33})
	fmt.Fprintln(w, "Prefix, width 33:", err != nil, prefix)
	// end::receivers[]

	// tag::admission-use[]
	for _, wire := range [][]byte{
		{192, 0, 2, 9, 24}, {192, 0, 2, 9, 33}, nil,
	} {
		p, err := admitPrefix(wire)
		fmt.Fprintln(w, p, err)
	}
	// end::admission-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
