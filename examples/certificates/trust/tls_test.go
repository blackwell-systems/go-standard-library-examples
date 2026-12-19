package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func configs() (server, client *tls.Config) {
	root, inter, leaf := chain()
	server = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{leaf.cert.Raw, inter.cert.Raw}, PrivateKey: leaf.key, Leaf: leaf.cert}}, MinVersion: tls.VersionTLS13, NextProtos: []string{"fixture"}, Time: func() time.Time { return at }}
	client = &tls.Config{RootCAs: pool(root), ServerName: "service.test", MinVersion: tls.VersionTLS13, NextProtos: []string{"fixture"}, Time: func() time.Time { return at }}
	return
}

// tag::handshake[]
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
func connect(t *testing.T, sc, cc *tls.Config) (*tls.Conn, *tls.Conn, error, error) {
	t.Helper()
	a, b := net.Pipe()
	t.Cleanup(func() { a.Close(); b.Close() })
	s, c := tls.Server(a, sc), tls.Client(b, cc)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- handshake(ctx, s) }()
	ce := handshake(ctx, c)
	se := <-done
	return s, c, se, ce
}
func TestTLSVerifiedConnection(t *testing.T) {
	sc, cc := configs()
	s, c, se, ce := connect(t, sc, cc)
	if se != nil || ce != nil {
		t.Fatal(se, ce)
	}
	state := c.ConnectionState()
	if !state.HandshakeComplete || len(state.VerifiedChains) == 0 || state.NegotiatedProtocol != "fixture" || state.Version != tls.VersionTLS13 {
		t.Fatal("state")
	}
	// connect cancels its handshake context before returning. Use a new I/O budget.
	deadline := time.Now().Add(3 * time.Second)
	s.SetDeadline(deadline)
	c.SetDeadline(deadline)
	done := make(chan error, 1)
	go func() { _, e := s.Write([]byte("ok")); done <- e }()
	var b [2]byte
	_, e := io.ReadFull(c, b[:])
	we := <-done
	if e != nil || we != nil || string(b[:]) != "ok" {
		t.Fatal(e, we)
	}
}
func TestTLSRejection(t *testing.T) {
	for _, kind := range []string{"name", "root", "alpn"} {
		t.Run(kind, func(t *testing.T) {
			sc, cc := configs()
			switch kind {
			case "name":
				cc.ServerName = "wrong.test"
			case "root":
				cc.RootCAs = x509.NewCertPool()
			case "alpn":
				cc.NextProtos = []string{"other"}
			}
			_, _, se, ce := connect(t, sc, cc)
			if se == nil || ce == nil {
				t.Fatal("unexpected handshake success", se, ce)
			}
		})
	}
}
func TestTLSAdditionalPolicy(t *testing.T) {
	sc, cc := configs()
	denied := errors.New("fixture policy rejection")
	called := false
	cc.VerifyConnection = func(cs tls.ConnectionState) error { called = len(cs.VerifiedChains) > 0; return denied }
	_, _, _, ce := connect(t, sc, cc)
	if !called || !errors.Is(ce, denied) {
		t.Fatal(called, ce)
	}
}
