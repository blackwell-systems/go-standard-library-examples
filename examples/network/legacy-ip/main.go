package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"slices"
)

func run(w io.Writer) error {
	// tag::views[]
	parsed := net.ParseIP("192.0.2.9")
	four := parsed.To4()
	fmt.Fprintln(w, len(parsed), len(four),
		bytes.Equal(parsed, four), parsed.Equal(four))

	owned := slices.Clone(parsed)
	four[3] = 10
	fmt.Fprintln(w, parsed, owned)
	// end::views[]

	// tag::cidr[]
	host, network, err := net.ParseCIDR("192.0.2.129/25")
	if err != nil {
		return err
	}
	fmt.Fprintln(w, host, network, network.Contains(host))

	mask := net.CIDRMask(25, 32)
	ones, bits := mask.Size()
	fmt.Fprintln(w, mask, ones, bits, host.Mask(mask))
	ones, bits = net.IPv4Mask(255, 0, 255, 0).Size()
	fmt.Fprintln(w, ones, bits)
	// end::cidr[]

	// tag::convert[]
	addr, ok := netip.AddrFromSlice(net.ParseIP("192.0.2.9"))
	fmt.Fprintln(w, addr, ok, addr.Unmap())
	// end::convert[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
