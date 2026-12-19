package packet

import (
	"errors"
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"
)

func socket(t *testing.T) *net.UDPConn {
	t.Helper()
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if err = c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return c
}

var errPacket = errors.New("packet exceeds limit")

// tag::bounded-packet[]
func readPacket(c *net.UDPConn, max int,
) ([]byte, netip.AddrPort, error) {
	if max < 0 || max > 65535 {
		return nil, netip.AddrPort{}, errPacket
	}
	b := make([]byte, max+1)
	n, peer, err := c.ReadFromUDPAddrPort(b)
	if err != nil {
		return nil, netip.AddrPort{}, err
	}
	if n > max {
		return nil, netip.AddrPort{}, errPacket
	}
	return b[:n], peer, nil
}

// end::bounded-packet[]

func TestPacketBoundaryAndEmpty(t *testing.T) {
	server, client := socket(t), socket(t)
	dst := server.LocalAddr().(*net.UDPAddr).AddrPort()
	src := client.LocalAddr().(*net.UDPAddr).AddrPort()
	for _, want := range []string{"oak", "", "x"} {
		n, err := client.WriteToUDPAddrPort([]byte(want), dst)
		if err != nil || n != len(want) {
			t.Fatal(n, err)
		}
		p, peer, err := readPacket(server, 3)
		if err != nil || string(p) != want || peer != src {
			t.Fatal(p, peer, err)
		}
	}
}
func TestOversizePacket(t *testing.T) {
	server, client := socket(t), socket(t)
	dst := server.LocalAddr().(*net.UDPAddr).AddrPort()
	if n, err := client.WriteToUDPAddrPort([]byte("cedar"), dst); err != nil || n != 5 {
		t.Fatal(n, err)
	}
	if p, peer, err := readPacket(server, 3); p != nil || peer.IsValid() || err == nil || ((runtime.GOOS == "linux" || runtime.GOOS == "darwin") && !errors.Is(err, errPacket)) {
		t.Fatal(p, peer, err)
	}
	if _, err := client.WriteToUDPAddrPort([]byte("ok"), dst); err != nil {
		t.Fatal(err)
	}
	if p, _, err := readPacket(server, 3); err != nil || string(p) != "ok" {
		t.Fatal(p, err)
	}
}
func TestConnectedUDP(t *testing.T) {
	server := socket(t)
	c, err := net.DialUDP("udp4", nil, server.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err = c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if n, err := c.Write([]byte("ok")); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	if p, _, err := readPacket(server, 3); err != nil || string(p) != "ok" {
		t.Fatal(p, err)
	}
	if _, err = c.WriteToUDP([]byte("x"), server.LocalAddr().(*net.UDPAddr)); !errors.Is(err, net.ErrWriteToConnected) {
		t.Fatal(err)
	}
}
