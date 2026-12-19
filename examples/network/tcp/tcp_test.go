package tcp

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func listener(t *testing.T) *net.TCPListener {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	if err = l.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return l
}
func deadline(c net.Conn) error { return c.SetDeadline(time.Now().Add(3 * time.Second)) }

// tag::exchange[]
func exchange(c *net.TCPConn, request []byte) ([]byte, error) {
	if n, err := c.Write(request); err != nil {
		return nil, err
	} else if n != len(request) {
		return nil, io.ErrShortWrite
	}
	if err := c.CloseWrite(); err != nil {
		return nil, err
	}
	reply, err := io.ReadAll(io.LimitReader(c, 4))
	if err != nil {
		return nil, err
	}
	if string(reply) != "ok" {
		return nil, errors.New("invalid reply")
	}
	return reply, nil
}

// end::exchange[]

func TestDialLifetimeAndHalfClose(t *testing.T) {
	l := listener(t)
	done := make(chan error, 1)
	go func() {
		c, err := l.AcceptTCP()
		if err != nil {
			done <- err
			return
		}
		defer c.Close()
		if err = deadline(c); err != nil {
			done <- err
			return
		}
		p, err := io.ReadAll(io.LimitReader(c, 4))
		if err != nil {
			done <- err
			return
		}
		if string(p) != "oak" {
			done <- errors.New("invalid request")
			return
		}
		_, err = c.Write([]byte("ok"))
		done <- err
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var d net.Dialer
	c, err := d.DialContext(ctx, "tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	cancel()
	if err := deadline(c); err != nil {
		t.Fatal(err)
	}
	got, err := exchange(c.(*net.TCPConn), []byte("oak"))
	if err != nil || string(got) != "ok" {
		t.Fatal(got, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestEstablishmentAndIOErrors(t *testing.T) {
	l := listener(t)
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	var d net.Dialer
	if c, err := d.DialContext(ctx, "tcp4", l.Addr().String()); c != nil || !errors.Is(err, context.DeadlineExceeded) {
		if c != nil {
			c.Close()
		}
		t.Fatal(c, err)
	}
	if err := l.SetDeadline(time.Now().Add(-time.Second)); err != nil {
		t.Fatal(err)
	}
	if c, err := l.AcceptTCP(); c != nil || !errors.Is(err, os.ErrDeadlineExceeded) {
		if c != nil {
			c.Close()
		}
		t.Fatal(c, err)
	}
}
func TestListenerClose(t *testing.T) {
	l := listener(t)
	ready := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		close(ready)
		c, err := l.AcceptTCP()
		if c != nil {
			c.Close()
		}
		done <- err
	}()
	<-ready
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, net.ErrClosed) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("accept did not complete")
	}
}

func TestListenContextLifetime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	cancel()
	if err := l.(*net.TCPListener).SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	var d net.Dialer
	dialctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	c, err := d.DialContext(dialctx, "tcp4", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	accepted, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
}
