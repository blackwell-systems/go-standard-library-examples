package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::sign[]
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	message := []byte("record:oak")
	sig := ed25519.Sign(priv, message)
	fmt.Fprintln(w, "original:", ed25519.Verify(pub, message, sig))
	changed := []byte("record:elm")
	fmt.Fprintln(w, "changed:", ed25519.Verify(pub, changed, sig))
	// end::sign[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
