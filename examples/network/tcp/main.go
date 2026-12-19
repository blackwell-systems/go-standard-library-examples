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

// tag::exchange[]
func readMessage(r io.Reader, max int) ([]byte, error) {
	p, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(p) > max {
		return nil, errors.New("message exceeds limit")
	}
	return p, nil
}

func exchange(c *net.TCPConn, request []byte, max int) ([]byte, error) {
	if _, err := c.Write(request); err != nil {
		return nil, err
	}
	if err := c.CloseWrite(); err != nil {
		return nil, err
	}
	return readMessage(c, max)
}

// end::exchange[]

// tag::serve[]
func serve(l *net.TCPListener) error {
	c, err := l.AcceptTCP()
	if err != nil {
		return err
	}
	defer c.Close()
	limit := time.Now().Add(3 * time.Second)
	if err := c.SetDeadline(limit); err != nil {
		return err
	}
	request, err := readMessage(c, 64)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(c, "%s has %d bytes", request, len(request))
	return err
}

// end::serve[]

func run(w io.Writer) error {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer l.Close()
	limit := time.Now().Add(3 * time.Second)
	if err := l.SetDeadline(limit); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- serve(l) }()

	ctx, cancel := context.WithDeadline(context.Background(), limit)
	defer cancel()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp4", l.Addr().String())
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.SetDeadline(limit); err != nil {
		return err
	}
	// tag::exchange-use[]
	reply, err := exchange(c.(*net.TCPConn), []byte("oak"), 64)
	fmt.Fprintf(w, "reply %q, error %v\n", reply, err)
	// end::exchange-use[]
	return <-done
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
