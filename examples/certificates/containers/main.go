package main

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
)

// tag::public[]
func readPublic(p []byte) (ed25519.PublicKey, error) {
	if len(p) > 4096 {
		return nil, errors.New("key too large")
	}
	key, err := x509.ParsePKIXPublicKey(p)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("unexpected key type")
	}
	return pub, nil
}

// end::public[]

func run(w io.Writer) error {
	edPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	// tag::containers[]
	edDER, err := x509.MarshalPKIXPublicKey(edPublic)
	if err != nil {
		return err
	}
	ecDER, err := x509.MarshalPKIXPublicKey(&ec.PublicKey)
	if err != nil {
		return err
	}
	key, err := readPublic(edDER)
	fmt.Fprintln(w, "Ed25519 key:", key.Equal(edPublic), err)
	_, err = readPublic(ecDER)
	fmt.Fprintln(w, "ECDSA key:", err)
	_, err = readPublic(append(edDER, 0))
	fmt.Fprintln(w, "one more byte:", err)

	sec1, err := x509.MarshalECPrivateKey(ec)
	if err != nil {
		return err
	}
	_, err = x509.ParsePKCS8PrivateKey(sec1)
	fmt.Fprintln(w, "SEC 1 as PKCS #8 fails:", err != nil)
	// end::containers[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
