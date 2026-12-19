package transport

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func tcpPair(t *testing.T) (*net.TCPConn, *net.TCPConn) {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err = l.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var d net.Dialer
	d.SetMultipathTCP(false)
	if d.MultipathTCP() {
		t.Fatal("dial policy")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := d.DialContext(ctx, "tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	s, err := l.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for _, x := range []net.Conn{c, s} {
		if err = x.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	return c.(*net.TCPConn), s
}

func TestTCPOptionsAndErrorLayers(t *testing.T) {
	c, s := tcpPair(t)
	for _, v := range []bool{false, true} {
		if err := c.SetNoDelay(v); err != nil {
			t.Fatal(err)
		}
		if err := c.SetKeepAlive(v); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.SetReadBuffer(4096); err != nil {
		t.Fatal(err)
	}
	if err := c.SetWriteBuffer(4096); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MultipathTCP(); err != nil {
		t.Fatal(err)
	}
	if n, err := c.Write([]byte{'x'}); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	var p [1]byte
	if n, err := s.Read(p[:]); n != 1 || err != nil || p[0] != 'x' {
		t.Fatal(n, err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	_, err := c.Write([]byte{'x'})
	var op *net.OpError
	if !errors.Is(err, net.ErrClosed) || !errors.As(err, &op) || op.Op != "write" {
		t.Fatal(err)
	}
}

func TestSyntaxErrors(t *testing.T) {
	_, _, err := net.SplitHostPort("2001:db8::1:443")
	var addr *net.AddrError
	if !errors.As(err, &addr) {
		t.Fatal(err)
	}
	var d net.Dialer
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := d.DialContext(ctx, "not-a-network", "127.0.0.1:1")
	if c != nil {
		c.Close()
		t.Fatal("unexpected connection")
	}
	var op *net.OpError
	var network net.UnknownNetworkError
	if !errors.As(err, &op) || !errors.As(err, &network) || op.Op != "dial" || network != "not-a-network" {
		t.Fatal(err)
	}
}
