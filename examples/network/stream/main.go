package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

// tag::read-frame[]
var errSize = errors.New("frame exceeds limit")

// readFrame returns io.EOF only when the stream ends between frames.
func readFrame(r io.Reader, max uint16) ([]byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint16(header[:])
	if n > max {
		return nil, errSize
	}
	p := make([]byte, n)
	if _, err := io.ReadFull(r, p); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF // The header promised more.
		}
		return nil, err
	}
	return p, nil
}

// end::read-frame[]

func frames(w io.Writer) error {
	// tag::frames[]
	client, server := net.Pipe()
	defer client.Close()
	limit := time.Now().Add(3 * time.Second)
	if err := client.SetDeadline(limit); err != nil {
		return err
	}
	sent := make(chan error, 1)
	go func() {
		defer server.Close()
		for _, p := range []string{"\x00", "\x03o", "ak\x00\x00\x00\x01x"} {
			if _, err := io.WriteString(server, p); err != nil {
				sent <- err
				return
			}
		}
		sent <- nil
	}()
	for {
		p, err := readFrame(client, 3)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "frame %q\n", p)
	}
	// end::frames[]
	fmt.Fprintln(w, "end of stream")
	return <-sent
}

func run(w io.Writer) error {
	if err := frames(w); err != nil {
		return err
	}
	// tag::frame-errors[]
	for _, wire := range []string{
		"", "\x00", "\x00\x03", "\x00\x03o", "\x00\x04leaf", "\x00\x00",
	} {
		r := bytes.NewReader([]byte(wire))
		p, err := readFrame(r, 3)
		fmt.Fprintf(w, "%q: frame %q, error %v, %d unread\n",
			wire, p, err, r.Len())
	}
	// end::frame-errors[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
