package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::configs[]
func configs() (server, client *tls.Config, err error) {
	root, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return nil, nil, err
	}
	server = &tls.Config{
		Certificates: []tls.Certificate{leaf.TLS(inter)},
		NextProtos:   []string{"greeting/1"},
		Time:         ca.Clock, // only for the example certificates
	}
	client = &tls.Config{
		RootCAs:    ca.Pool(root),
		ServerName: "service.test",
		NextProtos: []string{"greeting/1"},
		Time:       ca.Clock,
	}
	return server, client, nil
}

// end::configs[]

// tag::handshake[]
// handshake authenticates c within the deadline of ctx.
// After an error, the caller must close the connection.
func handshake(ctx context.Context, c *tls.Conn) error {
	deadline, ok := ctx.Deadline()
	if !ok {
		return errors.New("handshake needs a deadline")
	}
	if err := c.SetDeadline(deadline); err != nil {
		return err
	}
	if err := c.HandshakeContext(ctx); err != nil {
		return err
	}
	return c.SetDeadline(time.Time{})
}

// end::handshake[]

// tag::greet[]
func greet(c *tls.Conn) error {
	defer c.Close()
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()
	if err := handshake(ctx, c); err != nil {
		return err
	}
	err := c.SetDeadline(time.Now().Add(5 * time.Second))
	if err != nil {
		return err
	}
	_, err = io.WriteString(c, "hello")
	return err
}

// end::greet[]

func run(w io.Writer) error {
	serverConfig, clientConfig, err := configs()
	if err != nil {
		return err
	}
	a, b, err := ca.Pair()
	if err != nil {
		return err
	}
	defer a.Close()
	served := make(chan error, 1)
	go func() { served <- greet(tls.Server(b, serverConfig)) }()

	// tag::connect[]
	client := tls.Client(a, clientConfig)
	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Second)
	defer cancel()
	if err := handshake(ctx, client); err != nil {
		return err
	}
	cancel() // ends the handshake budget, not the connection

	state := client.ConnectionState()
	fmt.Fprintln(w, tls.VersionName(state.Version),
		state.NegotiatedProtocol, state.CurveID)
	fmt.Fprintln(w, "verified chains:", len(state.VerifiedChains))

	err = client.SetDeadline(time.Now().Add(5 * time.Second))
	if err != nil {
		return err
	}
	text, err := io.ReadAll(io.LimitReader(client, 64))
	fmt.Fprintf(w, "read %q, err=%v\n", text, err)
	// end::connect[]
	return <-served
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
