//go:build go1.27

package main

import (
	"crypto/mldsa"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::sign[]
	key, err := mldsa.GenerateKey(mldsa.MLDSA44())
	if err != nil {
		return err
	}
	msg := []byte("record:oak")
	order := &mldsa.Options{Context: "example.com order v1"}
	sig, err := key.Sign(nil, msg, order)
	if err != nil {
		return err
	}

	pub := key.PublicKey()
	fmt.Fprintln(w, pub.Parameters(), len(pub.Bytes()), len(sig))
	fmt.Fprintln(w, "original:", mldsa.Verify(pub, msg, sig, order))
	changed := []byte("record:elm")
	fmt.Fprintln(w, "changed:", mldsa.Verify(pub, changed, sig, order))
	invoice := &mldsa.Options{Context: "example.com invoice v1"}
	fmt.Fprintln(w, "other context:",
		mldsa.Verify(pub, msg, sig, invoice))
	// end::sign[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
