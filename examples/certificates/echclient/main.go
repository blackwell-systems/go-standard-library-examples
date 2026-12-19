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

// tag::classify-ech[]
// retryList reports whether err is an ECH rejection and returns the
// configurations that the server offered, if any.
func retryList(err error) ([]byte, bool) {
	rejection, ok := errors.AsType[*tls.ECHRejectionError](err)
	if !ok {
		return nil, false
	}
	return rejection.RetryConfigList, true
}

// end::classify-ech[]

func run(w io.Writer) error {
	root, err := ca.Issue(ca.Authority("root"), nil)
	if err != nil {
		return err
	}
	hidden, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "hidden.test"), root)
	if err != nil {
		return err
	}
	public, err := ca.Issue(
		ca.Leaf(x509.ExtKeyUsageServerAuth, "public.test"), root)
	if err != nil {
		return err
	}
	key, list, err := newKey(1, "public.test")
	if err != nil {
		return err
	}
	newerKey, _, err := newKey(2, "public.test")
	if err != nil {
		return err
	}
	// tag::ech-configs[]
	client := &tls.Config{
		RootCAs:                        ca.Pool(root),
		ServerName:                     "hidden.test",
		EncryptedClientHelloConfigList: list,
		Time:                           ca.Clock,
	}
	server := &tls.Config{
		Certificates: []tls.Certificate{
			hidden.TLS(), public.TLS()},
		EncryptedClientHelloKeys: []tls.EncryptedClientHelloKey{key},
		Time:                     ca.Clock,
	}
	// end::ech-configs[]

	try, err := ca.Try(server, client)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "matching key: accepted %t, err=%v\n",
		try.Client.ECHAccepted, try.HandshakeErr)

	// tag::ech-retry[]
	server = server.Clone()
	server.EncryptedClientHelloKeys = []tls.EncryptedClientHelloKey{
		newerKey}
	try, err = ca.Try(server, client)
	if err != nil {
		return err
	}
	list, rejected := retryList(try.HandshakeErr)
	fmt.Fprintf(w, "newer key: rejected %t, list offered %t\n",
		rejected, len(list) > 0)

	if len(list) > 0 { // retry once, for the same hidden name
		client = client.Clone()
		client.EncryptedClientHelloConfigList = list
		try, err = ca.Try(server, client)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "second attempt: accepted %t, err=%v\n",
			try.Client.ECHAccepted, try.HandshakeErr)
	}
	// end::ech-retry[]

	// tag::ech-without[]
	plain := &tls.Config{
		Certificates: []tls.Certificate{hidden.TLS(), public.TLS()},
		Time:         ca.Clock,
	}
	try, err = ca.Try(plain, client)
	if err != nil {
		return err
	}
	list, rejected = retryList(try.HandshakeErr)
	fmt.Fprintf(w, "no ECH support: rejected %t, list offered %t\n",
		rejected, len(list) > 0)

	plain.Certificates = []tls.Certificate{hidden.TLS()}
	try, err = ca.Try(plain, client)
	if err != nil {
		return err
	}
	_, rejected = retryList(try.HandshakeErr)
	fmt.Fprintf(w, "no public certificate: rejected %t, %T\n",
		rejected, try.HandshakeErr)
	// end::ech-without[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
