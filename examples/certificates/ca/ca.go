// Package ca issues certificates for the examples.
package ca

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"net"
	"time"
)

// Now is the instant at which the examples check certificates.
var Now = time.Date(2035, 1, 2, 0, 0, 0, 0, time.UTC)

// Clock returns Now. It serves as tls.Config.Time in the examples.
func Clock() time.Time { return Now }

// tag::issue[]
// Identity is a certificate with its private key.
type Identity struct {
	Cert *x509.Certificate
	Key  *ecdsa.PrivateKey
}

// Issue creates a key and has signer certify it under the template.
// With a nil signer, the certificate is self-signed.
func Issue(
	tmpl *x509.Certificate, signer *Identity,
) (*Identity, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	if signer == nil {
		signer = &Identity{Cert: tmpl, Key: key}
	}
	der, err := x509.CreateCertificate(rand.Reader,
		tmpl, signer.Cert, key.Public(), signer.Key)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return &Identity{Cert: cert, Key: key}, nil
}

// end::issue[]

// tag::templates[]
// Authority describes a certificate that may sign others.
func Authority(name string) *x509.Certificate {
	return &x509.Certificate{
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             Now.Add(-time.Hour),
		NotAfter:              Now.Add(24 * time.Hour),
		BasicConstraintsValid: true,
		IsCA:                  true,
		KeyUsage: x509.KeyUsageCertSign |
			x509.KeyUsageCRLSign,
	}
}

// Leaf describes the certificate of one service or client.
func Leaf(usage x509.ExtKeyUsage, names ...string) *x509.Certificate {
	return &x509.Certificate{
		DNSNames:              names,
		NotBefore:             Now.Add(-time.Hour),
		NotAfter:              Now.Add(time.Hour),
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{usage},
	}
}

// end::templates[]

// Chain issues a root, an intermediate authority and a leaf for name.
func Chain(usage x509.ExtKeyUsage, name string) (root, inter, leaf *Identity, err error) {
	if root, err = Issue(Authority("root"), nil); err != nil {
		return
	}
	if inter, err = Issue(Authority("intermediate"), root); err != nil {
		return
	}
	leaf, err = Issue(Leaf(usage, name), inter)
	return
}

// Pool returns a pool that holds the certificates of ids.
func Pool(ids ...*Identity) *x509.CertPool {
	pool := x509.NewCertPool()
	for _, id := range ids {
		pool.AddCert(id.Cert)
	}
	return pool
}

// tag::tls-certificate[]
// TLS combines the key with the chain that a peer needs, leaf first.
func (id *Identity) TLS(intermediates ...*Identity) tls.Certificate {
	chain := [][]byte{id.Cert.Raw}
	for _, inter := range intermediates {
		chain = append(chain, inter.Cert.Raw)
	}
	return tls.Certificate{
		Certificate: chain,
		PrivateKey:  id.Key,
		Leaf:        id.Cert,
	}
}

// end::tls-certificate[]

// Pair returns both ends of a connection on the loopback interface.
// All I/O on it fails after ten seconds unless a deadline is set again.
func Pair() (client, server net.Conn, err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	defer ln.Close()
	deadline := time.Now().Add(10 * time.Second)
	ln.(*net.TCPListener).SetDeadline(deadline)
	client, err = net.DialTimeout("tcp", ln.Addr().String(), 10*time.Second)
	if err != nil {
		return nil, nil, err
	}
	server, err = ln.Accept()
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	client.SetDeadline(deadline)
	server.SetDeadline(deadline)
	return client, server, nil
}
