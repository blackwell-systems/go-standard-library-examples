//go:build go1.20

package main

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha512"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::context[]
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	msg := []byte("record:oak")
	order := &ed25519.Options{Context: "example.com order v1"}
	sig, err := priv.Sign(nil, msg, order)
	if err != nil {
		return err
	}
	invoice := &ed25519.Options{Context: "example.com invoice v1"}
	fmt.Fprintln(w, "same context:",
		ed25519.VerifyWithOptions(pub, msg, sig, order))
	fmt.Fprintln(w, "other context:",
		ed25519.VerifyWithOptions(pub, msg, sig, invoice))
	fmt.Fprintln(w, "plain Verify:", ed25519.Verify(pub, msg, sig))
	// end::context[]

	// tag::prehash[]
	digest := sha512.Sum512(msg)
	ph := &ed25519.Options{
		Hash: crypto.SHA512, Context: "example.com order v1",
	}
	sig, err = priv.Sign(nil, digest[:], ph)
	if err != nil {
		return err
	}
	fmt.Fprintln(w, "prehash:",
		ed25519.VerifyWithOptions(pub, digest[:], sig, ph))
	_, err = priv.Sign(nil, msg, ph)
	fmt.Fprintln(w, "not a digest:", err)
	// end::prehash[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
