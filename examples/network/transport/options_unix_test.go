//go:build linux || darwin

package transport

import (
	"net"
	"syscall"
	"testing"
	"time"
)

func TestKeepAliveConfiguration(t *testing.T) {
	c, _ := tcpPair(t)
	if err := c.SetKeepAliveConfig(net.KeepAliveConfig{Enable: true, Idle: 30 * time.Second, Interval: 10 * time.Second, Count: 3}); err != nil {
		t.Fatal(err)
	}
	if err := c.SetKeepAliveConfig(net.KeepAliveConfig{Enable: false}); err != nil {
		t.Fatal(err)
	}
	// No assertion about probe scheduling, effective kernel buffers or timing.
}

func udpSocket(t *testing.T) *net.UDPConn {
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

func TestPacketMessageFlags(t *testing.T) {
	c, s := udpSocket(t), udpSocket(t)
	dst := s.LocalAddr().(*net.UDPAddr).AddrPort()
	src := c.LocalAddr().(*net.UDPAddr).AddrPort()
	for _, tc := range []struct {
		message   string
		truncated bool
	}{{"oak", false}, {"cedar", true}, {"ok", false}} {
		n, on, err := c.WriteMsgUDPAddrPort([]byte(tc.message), nil, dst)
		if n != len(tc.message) || on != 0 || err != nil {
			t.Fatal(n, on, err)
		}
		var buf [3]byte
		n, on, flags, peer, err := s.ReadMsgUDPAddrPort(buf[:], nil)
		if err != nil || on != 0 || peer != src || (flags&syscall.MSG_TRUNC != 0) != tc.truncated {
			t.Fatal(n, on, flags, peer, err)
		}
		want := tc.message
		if len(want) > len(buf) {
			want = want[:len(buf)]
		}
		if n != len(want) || string(buf[:n]) != want {
			t.Fatal(n, buf)
		}
	}
}
