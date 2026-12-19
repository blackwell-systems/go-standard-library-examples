//go:build linux || darwin

package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"
)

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

func exists(name string) bool {
	_, err := os.Lstat(name)
	return err == nil
}

func run(w io.Writer) error {
	dir, err := os.MkdirTemp("", "sock")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	// tag::handover[]
	name := filepath.Join(dir, "s")
	original, err := net.ListenUnix("unix",
		&net.UnixAddr{Name: name, Net: "unix"})
	if err != nil {
		return err
	}
	defer original.Close()
	original.SetUnlinkOnClose(false)
	replacement, err := duplicate(original)
	if err != nil {
		return err
	}
	defer replacement.Close()
	if err := original.Close(); err != nil {
		return err
	}
	fmt.Fprintln(w, "original closed, name present:", exists(name))
	// end::handover[]
	limit := time.Now().Add(3 * time.Second)
	if err := replacement.(*net.UnixListener).SetDeadline(limit); err != nil {
		return err
	}
	// tag::handover-use[]
	client, err := net.DialTimeout("unix", name, 3*time.Second)
	if err != nil {
		return err
	}
	defer client.Close()
	server, err := replacement.Accept()
	if err != nil {
		return err
	}
	defer server.Close()
	fmt.Fprintln(w, "replacement accepted a connection")

	if err := replacement.Close(); err != nil {
		return err
	}
	fmt.Fprintln(w, "replacement closed, name present:", exists(name))
	// end::handover-use[]
	return os.Remove(name)
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
