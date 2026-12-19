package resolver

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// reply handles the single uncompressed question produced by Go's resolver.
// This is a synthetic transport fixture, not a general DNS implementation.
func reply(query []byte, rcode byte, failAAAA bool) ([]byte, error) {
	if len(query) < 12 || binary.BigEndian.Uint16(query[4:6]) != 1 {
		return nil, errors.New("unexpected DNS question count")
	}
	end := 12
	for {
		if end >= len(query) {
			return nil, io.ErrUnexpectedEOF
		}
		n := int(query[end])
		end++
		if n == 0 {
			break
		}
		if n > 63 || end+n > len(query) {
			return nil, errors.New("invalid fixture label")
		}
		end += n
	}
	if end+4 > len(query) {
		return nil, io.ErrUnexpectedEOF
	}
	qtype := binary.BigEndian.Uint16(query[end : end+2])
	end += 4
	if failAAAA && qtype == 28 {
		rcode = 2 // SERVFAIL
	}
	response := append([]byte(nil), query[:end]...)
	// Set QR, RD, RA; clear the request's additional-record count (EDNS).
	response[2], response[3] = 0x81, 0x80|rcode
	clear(response[6:12])
	if rcode != 0 {
		return response, nil
	}
	if qtype != 1 {
		return response, nil
	}
	binary.BigEndian.PutUint16(response[6:8], 1)
	// Owner points to the question; A, IN, zero TTL, four address bytes.
	return append(response, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 0, 0, 4, 192, 0, 2, 17), nil
}

func serve(c net.Conn, code byte, failAAAA bool) error {
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	var header [2]byte
	if _, err := io.ReadFull(c, header[:]); err != nil {
		return err
	}
	size := binary.BigEndian.Uint16(header[:])
	q := make([]byte, size)
	if _, err := io.ReadFull(c, q); err != nil {
		return err
	}
	p, err := reply(q, code, failAAAA)
	if err != nil {
		return err
	}
	binary.BigEndian.PutUint16(header[:], uint16(len(p)))
	wire := append(header[:], p...)
	n, err := c.Write(wire)
	if err == nil && n != len(wire) {
		return io.ErrShortWrite
	}
	return err
}

func fixture(t *testing.T, code byte, failAAAA, strict bool) (*net.Resolver, *atomic.Int32) {
	t.Helper()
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
			if err := serve(b, code, failAAAA); err != nil {
				mu.Lock()
				failures = append(failures, err)
				mu.Unlock()
			}
		}()
		return a, nil
	}}
	return r, &calls
}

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
		ip = ip.Unmap() // Explicit IPv4-only policy.
		if !allowed.Contains(ip) {
			return nil, errors.New("candidate outside permitted prefix")
		}
		ips[i] = ip
	}
	return ips, nil
}

// end::resolve[]

func TestInjectedResolverAndAdmission(t *testing.T) {
	r, calls := fixture(t, 0, false, false)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	name := "book-fixture.invalid."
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
	ips, err := r.LookupNetIP(ctx, "ip4", "book-absent.invalid.")
	var dns *net.DNSError
	if len(ips) != 0 || !errors.As(err, &dns) || !dns.IsNotFound || calls.Load() == 0 {
		t.Fatal(ips, err, calls.Load())
	}
}

func TestCompositeStrictErrors(t *testing.T) {
	for _, strict := range []bool{false, true} {
		r, calls := fixture(t, 0, true, strict)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		ips, err := r.LookupNetIP(ctx, "ip", "book-mixed.invalid.")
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
