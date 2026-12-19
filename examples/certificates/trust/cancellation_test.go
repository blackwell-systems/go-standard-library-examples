package main

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

// signalWriteConn signals entry into Write before the underlying operation.
// Its peer never reads, so no ClientHello bytes can be transferred.
type signalWriteConn struct {
	net.Conn
	started chan struct{}
	once    sync.Once
}

func (c *signalWriteConn) Write(p []byte) (int, error) {
	c.once.Do(func() { close(c.started) })
	return c.Conn.Write(p)
}

func TestHandshakeCancellationBeforeCompletion(t *testing.T) {
	for _, active := range []bool{false, true} {
		name := "already-canceled"
		if active {
			name = "during-first-write"
		}
		t.Run(name, func(t *testing.T) {
			a, b := net.Pipe()
			defer a.Close()
			defer b.Close()
			wire := &signalWriteConn{Conn: a, started: make(chan struct{})}
			c := tls.Client(wire, &tls.Config{
				ServerName: "service.test", MinVersion: tls.VersionTLS13,
			})
			guard, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			ctx, cancel := context.WithCancel(guard)
			defer cancel()
			if !active {
				cancel()
				if err := c.HandshakeContext(ctx); !errors.Is(err, context.Canceled) {
					t.Fatal("pre-canceled handshake", err)
				}
			} else {
				done := make(chan struct{})
				go func() {
					defer close(done)
					select {
					case <-wire.started:
						cancel()
					case <-guard.Done():
					}
				}()
				err := c.HandshakeContext(ctx)
				// Release the observer even if a future implementation fails
				// before it reaches the transport's first write.
				stop()
				<-done
				if !errors.Is(err, context.Canceled) {
					t.Fatal("active handshake cancellation", err)
				}
				select {
				case <-wire.started:
				default:
					t.Fatal("handshake never reached write")
				}
			}
			if state := c.ConnectionState(); state.HandshakeComplete || len(state.VerifiedChains) != 0 {
				t.Fatal("canceled handshake established authentication")
			}
		})
	}
}
