package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::errors[]
	_, err := ecdh.P256().NewPublicKey([]byte{4})
	fmt.Fprintln(w, "import:", err)

	p256, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	p384, err := ecdh.P384().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	_, err = p256.ECDH(p384.PublicKey())
	fmt.Fprintln(w, "exchange:", err)

	x, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	zero, err := ecdh.X25519().NewPublicKey(make([]byte, 32))
	fmt.Fprintln(w, "import of zero bytes:", err)
	_, err = x.ECDH(zero)
	fmt.Fprintln(w, "exchange:", err)
	// end::errors[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
