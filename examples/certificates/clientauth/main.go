package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::mtls-config[]
func serverConfig(cert tls.Certificate, clients *x509.CertPool,
	mode tls.ClientAuthType) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   mode,
		ClientCAs:    clients, // never nil with a verifying mode
		Time:         ca.Clock,
	}
}

// end::mtls-config[]

// tag::require-verified[]
// clientName returns the one DNS name of a verified client.
func clientName(state tls.ConnectionState) (string, error) {
	if len(state.VerifiedChains) == 0 {
		return "", errors.New("no verified client certificate")
	}
	leaf := state.VerifiedChains[0][0]
	if len(leaf.DNSNames) != 1 {
		return "", errors.New("client certificate needs one name")
	}
	return leaf.DNSNames[0], nil
}

// end::require-verified[]

func describe(try ca.Attempt) string {
	if try.ServerErr != nil {
		return "rejected"
	}
	if _, err := clientName(try.Server); err == nil {
		return "verified"
	}
	if len(try.Server.PeerCertificates) > 0 {
		return "unverified"
	}
	return "no certificate"
}

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	foreign, err := ca.Issue(ca.Authority("foreign"), nil)
	if err != nil {
		return err
	}
	server, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "service.test"), root)
	if err != nil {
		return err
	}
	known, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageClientAuth, "client.test"), root)
	if err != nil {
		return err
	}
	stranger, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageClientAuth, "client.test"), foreign)
	if err != nil {
		return err
	}
	client := func(id *ca.Identity) *tls.Config {
		config := &tls.Config{
			RootCAs: ca.Pool(root), ServerName: "service.test",
			Time: ca.Clock,
		}
		if id != nil {
			// tag::client-certificate[]
			config.GetClientCertificate = func(
				*tls.CertificateRequestInfo) (*tls.Certificate, error) {
				cert := id.TLS()
				return &cert, nil
			}
			// end::client-certificate[]
		}
		return config
	}
	for _, mode := range []tls.ClientAuthType{
		tls.NoClientCert, tls.RequestClientCert, tls.RequireAnyClientCert,
		tls.VerifyClientCertIfGiven, tls.RequireAndVerifyClientCert,
	} {
		fmt.Fprintf(w, "%v:", mode)
		for _, id := range []*ca.Identity{nil, known, stranger} {
			try, err := ca.Try(serverConfig(
				server.TLS(), ca.Pool(root), mode), client(id))
			if err != nil {
				return err
			}
			fmt.Fprintf(w, " %s;", describe(try))
		}
		fmt.Fprintln(w)
	}
	// tag::late[]
	for _, version := range []uint16{tls.VersionTLS12, tls.VersionTLS13} {
		config := client(nil) // it has no certificate
		config.MaxVersion = version
		try, err := ca.Try(serverConfig(server.TLS(), ca.Pool(root),
			tls.RequireAndVerifyClientCert), config)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s handshake: %v\n",
			tls.VersionName(version), try.HandshakeErr)
		if try.HandshakeErr == nil {
			fmt.Fprintf(w, "  first read: %v\n", try.ReadErr)
		}
	}
	// end::late[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
