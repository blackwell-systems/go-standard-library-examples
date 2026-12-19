package main

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"time"
)

// This file stands in for a DNS server. It answers the single question
// in each query of Go's resolver and is not a general implementation.

const (
	nameError     = 3 // NXDOMAIN
	serverFailure = 2 // SERVFAIL
	typeA         = 1
	typeAAAA      = 28
)

// A zone returns the response code and IPv4 addresses for a question.
type zone func(name string, qtype uint16) (byte, []netip.Addr)

// dial connects a resolver to the zone. The connection is not a
// net.PacketConn, so each message has a two-byte length.
func (z zone) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	go serve(server, z)
	return client, nil
}

func serve(c net.Conn, z zone) error {
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	var header [2]byte
	if _, err := io.ReadFull(c, header[:]); err != nil {
		return err
	}
	query := make([]byte, binary.BigEndian.Uint16(header[:]))
	if _, err := io.ReadFull(c, query); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	p, err := reply(query, z)
	if err != nil {
		return err
	}
	wire := binary.BigEndian.AppendUint16(nil, uint16(len(p)))
	_, err = c.Write(append(wire, p...))
	return err
}

func reply(query []byte, z zone) ([]byte, error) {
	if len(query) < 12 || binary.BigEndian.Uint16(query[4:6]) != 1 {
		return nil, errors.New("unexpected DNS question count")
	}
	var name []byte
	end := 12
	for {
		if end >= len(query) {
			return nil, io.ErrUnexpectedEOF
		}
		n := int(query[end])
		end++
		if n == 0 {
			break
		}
		if n > 63 || end+n > len(query) {
			return nil, errors.New("invalid label")
		}
		name = append(append(name, query[end:end+n]...), '.')
		end += n
	}
	if end+4 > len(query) {
		return nil, io.ErrUnexpectedEOF
	}
	qtype := binary.BigEndian.Uint16(query[end:])
	end += 4
	code, addrs := z(string(name), qtype)
	if code != 0 || qtype != typeA {
		addrs = nil
	}
	p := append([]byte(nil), query[:end]...)
	p[2], p[3] = 0x81, 0x80|code // A response, recursion available.
	clear(p[6:12])
	binary.BigEndian.PutUint16(p[6:], uint16(len(addrs)))
	for _, a := range addrs {
		// Name from the question, type A, class IN, zero TTL, 4 bytes.
		p = append(p, 0xc0, 12, 0, 1, 0, 1, 0, 0, 0, 0, 0, 4)
		p = append(p, a.Unmap().AsSlice()...)
	}
	return p, nil
}
