package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"slices"
	"time"
)

// tag::records[]
// trees holds the records of the stand-in server.
func trees(name string, qtype uint16) (byte, []netip.Addr) {
	inside := netip.MustParseAddr("192.0.2.17")
	outside := netip.MustParseAddr("198.51.100.19")
	switch name {
	case "oak.test.":
		return 0, []netip.Addr{inside, inside.Next()}
	case "mixed.test.":
		return 0, []netip.Addr{inside, outside}
	case "half.test.":
		if qtype == typeAAAA {
			return serverFailure, nil
		}
		return 0, []netip.Addr{inside}
	}
	return nameError, nil
}

// end::records[]

// tag::resolve[]
func candidates(ctx context.Context, r *net.Resolver,
	name string, allowed netip.Prefix) ([]netip.Addr, error) {
	ips, err := r.LookupNetIP(ctx, "ip4", name)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, errors.New("no candidates")
	}
	for i, ip := range ips {
		ip = ip.Unmap() // A literal arrives as ::ffff:a.b.c.d.
		if !allowed.Contains(ip) {
			return nil, errors.New("candidate outside permitted prefix")
		}
		ips[i] = ip
	}
	return ips, nil
}

// end::resolve[]

func run(w io.Writer) error {
	// tag::resolve-use[]
	r := &net.Resolver{PreferGo: true, Dial: zone(trees).dial}
	allowed := netip.MustParsePrefix("192.0.2.0/24")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, name := range []string{
		"oak.test.", "mixed.test.", "192.0.2.30", "absent.test.",
	} {
		ips, err := candidates(ctx, r, name, allowed)
		var dns *net.DNSError
		switch {
		case errors.As(err, &dns):
			fmt.Fprintln(w, name, "not found:", dns.IsNotFound)
		case err != nil:
			fmt.Fprintln(w, name, err)
		default:
			slices.SortFunc(ips, netip.Addr.Compare)
			fmt.Fprintln(w, name, ips)
		}
	}
	// end::resolve-use[]

	// tag::strict[]
	for _, strict := range []bool{false, true} {
		r := &net.Resolver{
			PreferGo: true, StrictErrors: strict, Dial: zone(trees).dial,
		}
		ips, err := r.LookupNetIP(ctx, "ip", "half.test.")
		var dns *net.DNSError
		temporary := errors.As(err, &dns) && dns.IsTemporary
		fmt.Fprintln(w, "strict:", strict, ips, "temporary:", temporary)
	}
	// end::strict[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
