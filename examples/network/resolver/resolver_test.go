package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixture(t *testing.T, code byte, failAAAA, strict bool) (*net.Resolver, *atomic.Int32) {
	t.Helper()
	z := func(_ string, qtype uint16) (byte, []netip.Addr) {
		if failAAAA && qtype == typeAAAA {
			return serverFailure, nil
		}
		return code, []netip.Addr{netip.MustParseAddr("192.0.2.17")}
	}
	var calls atomic.Int32
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	closed := false
	t.Cleanup(func() {
		mu.Lock()
		closed = true
		mu.Unlock()
		wg.Wait()
		mu.Lock()
		defer mu.Unlock()
		for _, err := range failures {
			t.Error(err)
		}
	})
	r := &net.Resolver{PreferGo: true, StrictErrors: strict, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		if network != "udp" && network != "tcp" {
			return nil, fmt.Errorf("unexpected transport %q", network)
		}
		if _, err := netip.ParseAddrPort(address); err != nil {
			return nil, fmt.Errorf("resolver dial target: %w", err)
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		mu.Lock()
		if closed {
			mu.Unlock()
			return nil, net.ErrClosed
		}
		wg.Add(1)
		mu.Unlock()
		calls.Add(1)
		a, b := net.Pipe() // not PacketConn; DNS messages use a two-byte length.
		go func() {
			defer wg.Done()
			if err := serve(b, z); err != nil {
				mu.Lock()
				failures = append(failures, err)
				mu.Unlock()
			}
		}()
		return a, nil
	}}
	return r, &calls
}

func TestInjectedResolverAndAdmission(t *testing.T) {
	r, calls := fixture(t, 0, false, false)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	name := "oak.test."
	allowed := netip.MustParsePrefix("192.0.2.0/24")
	ips, err := candidates(ctx, r, name, allowed)
	if err != nil || len(ips) != 1 || ips[0] != netip.MustParseAddr("192.0.2.17") || calls.Load() == 0 {
		t.Fatal(ips, err, calls.Load())
	}
	if ips, err := candidates(ctx, r, name, netip.MustParsePrefix("198.51.100.0/24")); ips != nil || err == nil {
		t.Fatal(ips, err)
	}
	before := calls.Load()
	ips, err = candidates(ctx, r, "192.0.2.19", allowed)
	if err != nil || len(ips) != 1 || ips[0] != netip.MustParseAddr("192.0.2.19") || calls.Load() != before {
		t.Fatal(ips, err, calls.Load(), before)
	}
}

func TestDNSNotFound(t *testing.T) {
	r, calls := fixture(t, 3, false, false) // NXDOMAIN
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := r.LookupNetIP(ctx, "ip4", "absent.test.")
	var dns *net.DNSError
	if len(ips) != 0 || !errors.As(err, &dns) || !dns.IsNotFound || calls.Load() == 0 {
		t.Fatal(ips, err, calls.Load())
	}
}

func TestCompositeStrictErrors(t *testing.T) {
	for _, strict := range []bool{false, true} {
		r, calls := fixture(t, 0, true, strict)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		ips, err := r.LookupNetIP(ctx, "ip", "half.test.")
		cancel()
		if calls.Load() < 2 {
			t.Fatal("missing composite queries", calls.Load())
		}
		if strict {
			var dns *net.DNSError
			if len(ips) != 0 || !errors.As(err, &dns) || !dns.IsTemporary {
				t.Fatal(strict, ips, err)
			}
		} else if err != nil || len(ips) != 1 || ips[0].Unmap() != netip.MustParseAddr("192.0.2.17") {
			t.Fatal(strict, ips, err)
		}
	}
}
