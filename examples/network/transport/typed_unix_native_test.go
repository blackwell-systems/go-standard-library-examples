//go:build go1.26 && (linux || darwin)

package transport

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestTypedUnix(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "book-net-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	remote := &net.UnixAddr{Name: filepath.Join(dir, "s"), Net: "unix"}
	l, err := net.ListenUnix("unix", remote)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err = l.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var d net.Dialer
	c, err := d.DialUnix(ctx, "unix", nil, remote)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, err := l.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cancel()
	for _, x := range []net.Conn{c, s} {
		if err = x.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := c.Write([]byte{'x'}); n != 1 || err != nil {
		t.Fatal(n, err)
	}
	var p [1]byte
	if n, err := s.Read(p[:]); n != 1 || err != nil || p[0] != 'x' {
		t.Fatal(n, err)
	}
}
