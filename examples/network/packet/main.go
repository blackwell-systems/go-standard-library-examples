package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"time"
)

// tag::bounded-packet[]
var errPacket = errors.New("packet exceeds limit")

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

// loopback opens a socket with a system-selected port and a deadline.
func loopback() (*net.UDPConn, error) {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

func run(w io.Writer) error {
	server, err := loopback()
	if err != nil {
		return err
	}
	defer server.Close()
	client, err := loopback()
	if err != nil {
		return err
	}
	defer client.Close()
	// tag::packets[]
	dst := server.LocalAddr().(*net.UDPAddr).AddrPort()
	src := client.LocalAddr().(*net.UDPAddr).AddrPort()
	for _, s := range []string{"oak", "", "cedar", "ok"} {
		if _, err := client.WriteToUDPAddrPort([]byte(s), dst); err != nil {
			return err
		}
		p, peer, err := readPacket(server, 3)
		if err != nil {
			fmt.Fprintf(w, "%q: rejected\n", s)
			continue
		}
		fmt.Fprintf(w, "%q: received %q, from client: %t\n",
			s, p, peer == src)
	}
	// end::packets[]

	// tag::connected[]
	c, err := net.DialUDP("udp4", nil, net.UDPAddrFromAddrPort(dst))
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Write([]byte("elm"))
	fmt.Fprintln(w, "Write:", err)
	_, err = c.WriteToUDPAddrPort([]byte("elm"), dst)
	fmt.Fprintln(w, "WriteTo:", errors.Is(err, net.ErrWriteToConnected))
	// end::connected[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
