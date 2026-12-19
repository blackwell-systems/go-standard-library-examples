//go:build go1.26

package transport

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"
	"time"
)

// The caller has already admitted the destination under its policy.
// tag::dial-admitted[]
func dialAdmitted(ctx context.Context, d *net.Dialer,
	remote netip.AddrPort,
) (*net.TCPConn, error) {
	if !remote.IsValid() || !remote.Addr().Is4() || remote.Port() == 0 {
		return nil, errors.New("invalid admitted endpoint")
	}
	return d.DialTCP(ctx, "tcp4", netip.AddrPort{}, remote)
}

// end::dial-admitted[]

func TestTypedTCP(t *testing.T) {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err = l.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	remote := l.Addr().(*net.TCPAddr).AddrPort()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var d net.Dialer
	d.SetMultipathTCP(false)
	c, err := dialAdmitted(ctx, &d, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, err := l.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cancel()
	for _, x := range []net.Conn{c, s} {
		if err = x.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if c.RemoteAddr().(*net.TCPAddr).AddrPort() != remote {
		t.Fatal("remote mismatch")
	}
	if n, err := c.Write([]byte{'x'}); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	var p [1]byte
	if n, err := s.Read(p[:]); n != 1 || err != nil || p[0] != 'x' {
		t.Fatal(n, err)
	}
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	if c, err := d.DialTCP(expired, "tcp4", netip.AddrPort{}, remote); c != nil || !errors.Is(err, context.DeadlineExceeded) {
		if c != nil {
			c.Close()
		}
		t.Fatal(err)
	}
	if c, err := dialAdmitted(context.Background(), &d, netip.AddrPort{}); c != nil || err == nil {
		if c != nil {
			c.Close()
		}
		t.Fatal(err)
	}
}

func TestTypedUDP(t *testing.T) {
	s, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	remote := s.LocalAddr().(*net.UDPAddr).AddrPort()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var d net.Dialer
	c, err := d.DialUDP(ctx, "udp4", netip.AddrPort{}, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	cancel()
	for _, x := range []net.Conn{c, s} {
		if err = x.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := c.Write([]byte{'x'}); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	var p [1]byte
	n, peer, err := s.ReadFromUDPAddrPort(p[:])
	if n != 1 || err != nil || p[0] != 'x' || peer != c.LocalAddr().(*net.UDPAddr).AddrPort() {
		t.Fatal(n, peer, err)
	}
}
