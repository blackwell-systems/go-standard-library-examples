//go:build linux || darwin

package local

import (
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func path(t *testing.T) string {
	t.Helper()
	// A short private directory avoids target-specific sockaddr path limits.
	dir, err := os.MkdirTemp("/tmp", "book-sock-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return filepath.Join(dir, "s")
}

func listener(t *testing.T, name string) *net.UnixListener {
	t.Helper()
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: name, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

func TestUnlinkOwnership(t *testing.T) {
	first := path(t)
	l := listener(t, first)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(first); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("default unlink", err)
	}
	second := path(t)
	l = listener(t, second)
	l.SetUnlinkOnClose(false)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(second); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("retained path", err)
	}
	if err := os.Remove(second); err != nil {
		t.Fatal(err)
	}
}

// tag::duplicate-listener[]
func duplicate(l *net.UnixListener) (net.Listener, error) {
	f, err := l.File()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return net.FileListener(f)
}

// end::duplicate-listener[]

func TestFileListenerAndConnectionOwnership(t *testing.T) {
	name := path(t)
	original := listener(t, name)
	original.SetUnlinkOnClose(false)
	replacement, err := duplicate(original)
	if err != nil {
		t.Fatal(err)
	}
	defer replacement.Close()
	if err := original.Close(); err != nil {
		t.Fatal(err)
	}
	if err := replacement.(*net.UnixListener).SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	client, err := net.DialTimeout("unix", name, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	accepted, err := replacement.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer accepted.Close()
	f, err := accepted.(*net.UnixConn).File()
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	copied, err := net.FileConn(f)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := accepted.Close(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []net.Conn{client, copied} {
		if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	if n, err := client.Write([]byte("ok")); n != 2 || err != nil {
		t.Fatal(n, err)
	}
	var got [2]byte
	if _, err := io.ReadFull(copied, got[:]); err != nil || string(got[:]) != "ok" {
		t.Fatal(got, err)
	}
	if err := replacement.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(name); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("FileListener did not own unlink", err)
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
}
