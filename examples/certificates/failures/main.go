package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::classify[]
func classify(err error) string {
	if errors.Is(err, context.Canceled) ||
		errors.Is(err, context.DeadlineExceeded) {
		return "interrupted"
	}
	var refused *tls.CertificateVerificationError
	if errors.As(err, &refused) {
		return fmt.Sprintf("certificate refused: %T", refused.Err)
	}
	var header tls.RecordHeaderError
	if errors.As(err, &header) {
		return fmt.Sprintf("not TLS, starts with %q",
			header.RecordHeader[:])
	}
	return err.Error()
}

// end::classify[]

func run(w io.Writer) error {
	root, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return err
	}
	server := &tls.Config{
		Certificates: []tls.Certificate{leaf.TLS(inter)},
		NextProtos:   []string{"greeting/1"},
		Time:         ca.Clock,
	}
	// tag::changes[]
	base := &tls.Config{
		RootCAs: ca.Pool(root), ServerName: "service.test",
		NextProtos: []string{"greeting/1"}, Time: ca.Clock,
	}
	otherName := base.Clone()
	otherName.ServerName = "other.test"
	otherRoots := base.Clone()
	otherRoots.RootCAs = x509.NewCertPool()
	otherProtocol := base.Clone()
	otherProtocol.NextProtos = []string{"greeting/2"}
	oldVersion := base.Clone()
	oldVersion.MinVersion = tls.VersionTLS10
	oldVersion.MaxVersion = tls.VersionTLS11
	// end::changes[]
	for _, c := range []struct {
		name   string
		client *tls.Config
	}{
		{"other name", otherName},
		{"no roots", otherRoots},
		{"other protocol", otherProtocol},
		{"old version", oldVersion},
	} {
		try, err := ca.Try(server, c.client)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s: %s\n", c.name, classify(try.HandshakeErr))
	}
	return transport(w, base)
}

// transport shows failures below TLS.
func transport(w io.Writer, config *tls.Config) error {
	a, b, err := ca.Pair()
	if err != nil {
		return err
	}
	defer a.Close()
	defer b.Close()
	if _, err := io.WriteString(b, "220 mail.test ready\r\n"); err != nil {
		return err
	}
	err = tls.Client(a, config).Handshake()
	fmt.Fprintf(w, "plaintext server: %s\n", classify(err))

	silent, other := net.Pipe() // nobody reads from it
	defer silent.Close()
	defer other.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = tls.Client(silent, config).HandshakeContext(ctx)
	fmt.Fprintf(w, "canceled: %s\n", classify(err))
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
