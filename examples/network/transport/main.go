package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"time"
)

// tag::dial-admitted[]
func dialAdmitted(ctx context.Context, d *net.Dialer,
	remote netip.AddrPort,
) (*net.TCPConn, error) {
	if !remote.Addr().Is4() || remote.Port() == 0 {
		return nil, errors.New("not an admitted endpoint")
	}
	return d.DialTCP(ctx, "tcp4", netip.AddrPort{}, remote)
}

// end::dial-admitted[]

func run(w io.Writer) error {
	// tag::dial-use[]
	loopback := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}
	l, err := net.ListenTCP("tcp4", loopback)
	if err != nil {
		return err
	}
	defer l.Close()
	limit := time.Now().Add(3 * time.Second)
	if err := l.SetDeadline(limit); err != nil {
		return err
	}
	remote := l.Addr().(*net.TCPAddr).AddrPort()

	var d net.Dialer
	ctx, cancel := context.WithDeadline(context.Background(), limit)
	defer cancel()
	client, err := dialAdmitted(ctx, &d, remote)
	if err != nil {
		return err
	}
	defer client.Close()
	cancel() // The connection exists, so this no longer affects it.

	server, err := l.AcceptTCP()
	if err != nil {
		return err
	}
	defer server.Close()
	// end::dial-use[]

	// tag::after-cancel[]
	if err := errors.Join(client.SetDeadline(limit),
		server.SetDeadline(limit)); err != nil {
		return err
	}
	if _, err := io.WriteString(client, "oak"); err != nil {
		return err
	}
	var p [3]byte
	_, err = io.ReadFull(server, p[:])
	fmt.Fprintf(w, "received %q, error %v\n", p[:], err)

	_, err = dialAdmitted(ctx, &d, remote)
	fmt.Fprintln(w, "canceled:", errors.Is(err, context.Canceled))
	// end::after-cancel[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
