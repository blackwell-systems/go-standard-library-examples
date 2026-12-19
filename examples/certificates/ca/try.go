package ca

import (
	"context"
	"crypto/tls"
	"time"
)

// Attempt describes one connection made by Try.
type Attempt struct {
	Client, Server tls.ConnectionState
	ServerErr      error // from the handshake of the server
	HandshakeErr   error // from the handshake of the client
	ReadErr        error // from the first read of the client after that
}

// Try makes one loopback connection. After its handshake the server sends
// a byte, which the client reads. Try returns an error only if it cannot
// make the connection; the outcome of the handshakes is in the Attempt.
func Try(server, client *tls.Config) (Attempt, error) {
	a, b, err := Pair()
	if err != nil {
		return Attempt{}, err
	}
	defer a.Close()
	defer b.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var try Attempt
	c, s := tls.Client(a, client), tls.Server(b, server)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if try.ServerErr = s.HandshakeContext(ctx); try.ServerErr == nil {
			s.Write([]byte{1})
		}
	}()
	try.HandshakeErr = c.HandshakeContext(ctx)
	if try.HandshakeErr == nil {
		_, try.ReadErr = c.Read(make([]byte, 1))
	}
	try.Client = c.ConnectionState()
	// A client that refuses the server has sent an alert or will close.
	if try.HandshakeErr != nil {
		a.Close()
	}
	<-done
	try.Server = s.ConnectionState()
	return try, nil
}
