package main

import (
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"os"
	"slices"
	"sync/atomic"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::ticket-protection[]
// bindTickets makes tickets of server unusable when generation changes.
func bindTickets(server *tls.Config, generation *atomic.Int64) {
	mark := func() []byte {
		return fmt.Appendf(nil, "example.test/generation %d",
			generation.Load())
	}
	server.WrapSession = func(
		cs tls.ConnectionState, s *tls.SessionState) ([]byte, error) {
		s.Extra = append(s.Extra, mark())
		return server.EncryptTicket(cs, s)
	}
	server.UnwrapSession = func(ticket []byte,
		cs tls.ConnectionState) (*tls.SessionState, error) {
		s, err := server.DecryptTicket(ticket, cs)
		if err != nil || s == nil {
			return nil, err
		}
		want := string(mark())
		if !slices.ContainsFunc(s.Extra,
			func(e []byte) bool { return string(e) == want }) {
			return nil, nil
		}
		return s, nil
	}
}

// end::ticket-protection[]

func run(w io.Writer) error {
	root, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return err
	}
	server := &tls.Config{
		Certificates: []tls.Certificate{leaf.TLS(inter)},
		Time:         ca.Clock,
	}
	var generation atomic.Int64
	bindTickets(server, &generation)

	clients := map[string]*tls.Config{}
	for _, name := range []string{"A", "B"} {
		clients[name] = &tls.Config{
			RootCAs: ca.Pool(root), ServerName: "service.test",
			ClientSessionCache: tls.NewLRUClientSessionCache(4),
			Time:               ca.Clock,
		}
	}
	connect := func(name string) error {
		try, err := ca.Try(server, clients[name])
		if err != nil {
			return err
		}
		if try.HandshakeErr != nil {
			return try.HandshakeErr
		}
		fmt.Fprintf(w, "%s: resumed %t\n", name, try.Client.DidResume)
		return nil
	}
	var old, next [32]byte
	rand.Read(old[:]) // it never returns an error
	rand.Read(next[:])

	// tag::rotate-ticket-keys[]
	server.SetSessionTicketKeys([][32]byte{old})
	for _, name := range []string{"A", "B"} {
		if err := connect(name); err != nil {
			return err
		}
	}
	fmt.Fprintln(w, "next key first, old key kept")
	server.SetSessionTicketKeys([][32]byte{next, old})
	if err := connect("A"); err != nil {
		return err
	}
	fmt.Fprintln(w, "old key dropped")
	server.SetSessionTicketKeys([][32]byte{next})
	for _, name := range []string{"B", "A"} {
		if err := connect(name); err != nil {
			return err
		}
	}
	fmt.Fprintln(w, "generation changed")
	generation.Add(1)
	// end::rotate-ticket-keys[]
	return connect("A")
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
