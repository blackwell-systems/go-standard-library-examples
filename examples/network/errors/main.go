package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

// tag::classify[]
func classify(err error) string {
	var op *net.OpError
	where := "before any operation"
	if errors.As(err, &op) {
		where = "during " + op.Op
	}
	var addr *net.AddrError
	var network net.UnknownNetworkError
	switch {
	case errors.As(err, &addr):
		return where + ": bad address, " + addr.Err
	case errors.As(err, &network):
		return where + ": " + network.Error()
	case errors.Is(err, net.ErrClosed):
		return where + ": already closed"
	case errors.Is(err, context.DeadlineExceeded),
		errors.Is(err, os.ErrDeadlineExceeded):
		return where + ": out of time"
	}
	return where + ": other failure"
}

// end::classify[]

func run(w io.Writer) error {
	// tag::failures[]
	_, _, err := net.SplitHostPort("2001:db8::1:443")
	fmt.Fprintln(w, classify(err))
	_, err = net.Dial("carrier-pigeon", "127.0.0.1:443")
	fmt.Fprintln(w, classify(err))

	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer l.Close()
	expired, cancel := context.WithTimeout(context.Background(), 0)
	defer cancel()
	var d net.Dialer
	_, err = d.DialContext(expired, "tcp4", l.Addr().String())
	fmt.Fprintln(w, classify(err))
	err = l.(*net.TCPListener).SetDeadline(time.Now())
	if err != nil {
		return err
	}
	_, err = l.Accept()
	fmt.Fprintln(w, classify(err))
	if err := l.Close(); err != nil {
		return err
	}
	_, err = l.Accept()
	fmt.Fprintln(w, classify(err))
	// end::failures[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
