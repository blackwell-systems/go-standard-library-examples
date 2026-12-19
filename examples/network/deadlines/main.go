package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func run(w io.Writer) error {
	// tag::read-deadline[]
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	past := time.Now().Add(-time.Second)
	if err := a.SetReadDeadline(past); err != nil {
		return err
	}
	buf := make([]byte, 4)
	n, err := a.Read(buf)
	fmt.Fprintln(w, n, errors.Is(err, os.ErrDeadlineExceeded))

	soon := time.Now().Add(3 * time.Second)
	if err := errors.Join(a.SetDeadline(soon),
		b.SetDeadline(soon)); err != nil {
		return err
	}
	go b.Write([]byte("oak"))
	n, err = a.Read(buf)
	fmt.Fprintf(w, "%q %v\n", buf[:n], err)
	// end::read-deadline[]

	// tag::partial-write[]
	type result struct {
		n   int
		err error
	}
	done := make(chan result)
	go func() {
		n, err := b.Write([]byte("leaf"))
		done <- result{n, err}
	}()
	if _, err := io.ReadFull(a, buf[:1]); err != nil {
		return err
	}
	if err := b.SetWriteDeadline(past); err != nil {
		return err
	}
	r := <-done
	fmt.Fprintln(w, "accepted:", r.n,
		errors.Is(r.err, os.ErrDeadlineExceeded))
	// end::partial-write[]

	// tag::peer-close[]
	if err := b.Close(); err != nil {
		return err
	}
	_, err = a.Read(buf)
	fmt.Fprintln(w, "peer closed:", err)
	if err := a.Close(); err != nil {
		return err
	}
	_, err = a.Read(buf)
	fmt.Fprintln(w, "closed here:", err)
	// end::peer-close[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
