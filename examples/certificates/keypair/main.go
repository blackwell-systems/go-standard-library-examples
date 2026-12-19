package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"os"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::pem[]
func chainPEM(ids ...*ca.Identity) []byte {
	var text []byte
	for _, id := range ids {
		text = append(text, pem.EncodeToMemory(
			&pem.Block{Type: "CERTIFICATE", Bytes: id.Cert.Raw})...)
	}
	return text
}

func keyPEM(id *ca.Identity) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(id.Key)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(
		&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// end::pem[]

func run(w io.Writer) error {
	_, inter, leaf, err := ca.Chain(
		x509.ExtKeyUsageServerAuth, "service.test")
	if err != nil {
		return err
	}
	key, err := keyPEM(leaf)
	if err != nil {
		return err
	}
	// tag::keypair[]
	for _, c := range []struct {
		order string
		chain []byte
	}{
		{"leaf first", chainPEM(leaf, inter)},
		{"intermediate first", chainPEM(inter, leaf)},
		{"no intermediate", chainPEM(leaf)},
	} {
		cert, err := tls.X509KeyPair(c.chain, key)
		if err != nil {
			fmt.Fprintf(w, "%s: %v\n", c.order, err)
			continue
		}
		fmt.Fprintf(w, "%s: %d certificates for %v\n",
			c.order, len(cert.Certificate), cert.Leaf.DNSNames)
	}
	// end::keypair[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
