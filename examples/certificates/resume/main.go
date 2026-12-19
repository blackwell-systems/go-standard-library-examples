package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"sync/atomic"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

var errBlocked = errors.New("client is blocked")

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	server, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test"), root)
	if err != nil {
		return err
	}
	user, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageClientAuth, "client.test"), root)
	if err != nil {
		return err
	}
	client := &tls.Config{
		RootCAs: ca.Pool(root), ServerName: "service.test",
		Certificates:       []tls.Certificate{user.TLS()},
		ClientSessionCache: tls.NewLRUClientSessionCache(4),
		Time:               ca.Clock,
	}
	// Try returns after both handshakes, so plain counters suffice.
	var peerCalls, connectionCalls int

	// tag::resume-base[]
	base := &tls.Config{
		Certificates: []tls.Certificate{server.TLS()},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    ca.Pool(root),
		Time:         ca.Clock,
		VerifyPeerCertificate: func(
			[][]byte, [][]*x509.Certificate) error {
			peerCalls++
			return nil
		},
		VerifyConnection: func(tls.ConnectionState) error {
			connectionCalls++
			return nil
		},
	}
	// end::resume-base[]

	// tag::resume-policy[]
	var blocked atomic.Bool
	strict := base.Clone()
	strict.VerifyPeerCertificate = func(
		[][]byte, [][]*x509.Certificate) error {
		peerCalls++
		return errBlocked
	}
	strict.VerifyConnection = func(tls.ConnectionState) error {
		connectionCalls++
		if blocked.Load() {
			return errBlocked
		}
		return nil
	}
	var current atomic.Pointer[tls.Config]
	base.GetConfigForClient = func(
		*tls.ClientHelloInfo) (*tls.Config, error) {
		return current.Load(), nil // nil selects base
	}
	// end::resume-policy[]

	attempt := func(name string) error {
		peerCalls, connectionCalls = 0, 0
		try, err := ca.Try(base, client)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: resumed %t, peer %d, connection %d, err=%v\n",
			name, try.Server.DidResume,
			peerCalls, connectionCalls, try.ServerErr)
		return nil
	}
	// tag::resume-use[]
	if err := attempt("base"); err != nil {
		return err
	}
	current.Store(strict)
	if err := attempt("strict"); err != nil {
		return err
	}
	blocked.Store(true)
	// end::resume-use[]
	return attempt("blocked")
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
