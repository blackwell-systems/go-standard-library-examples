package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/blackwell-systems/go-standard-library-examples/examples/certificates/ca"
)

// tag::bundle[]
var errBundle = errors.New("damaged, foreign or missing block")

func readBundle(data []byte) ([]*x509.Certificate, error) {
	begins := bytes.Count(data, []byte("-----BEGIN "))
	ends := bytes.Count(data, []byte("-----END "))
	var certs []*x509.Certificate
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			return nil, errBundle
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, err
		}
		certs = append(certs, cert)
	}
	if len(certs) == 0 || len(certs) != begins || len(certs) != ends {
		return nil, errBundle
	}
	return certs, nil
}

// end::bundle[]

func encode(id *ca.Identity) []byte {
	return pem.EncodeToMemory(
		&pem.Block{Type: "CERTIFICATE", Bytes: id.Cert.Raw})
}

func run(w io.Writer) error {
	first, err := ca.Issue(ca.Authority("first"), nil)
	if err != nil {
		return err
	}
	second, err := ca.Issue(ca.Authority("second"), nil)
	if err != nil {
		return err
	}
	// tag::bundle-use[]
	one, two := encode(first), encode(second)
	damaged := bytes.Replace(two, []byte("\nMII"), []byte("\n!II"), 1)
	for _, c := range []struct {
		name string
		data []byte
	}{
		{"complete", slices.Concat(one, two)},
		{"damaged", slices.Concat(one, damaged)},
	} {
		certs, err := readBundle(c.data)
		fmt.Fprintf(w, "%s: readBundle %d, err=%v\n",
			c.name, len(certs), err)
		pool := x509.NewCertPool()
		fmt.Fprintf(w, "  AppendCertsFromPEM %t, has both: %t\n",
			pool.AppendCertsFromPEM(c.data),
			pool.Equal(ca.Pool(first, second)))
	}
	// end::bundle-use[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
