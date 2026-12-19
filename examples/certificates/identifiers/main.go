package main

import (
	"crypto/x509"
	"encoding/asn1"
	"fmt"
	"io"
	"os"
)

func run(w io.Writer) error {
	// tag::oid[]
	policies := asn1.ObjectIdentifier{2, 5, 29, 32}
	element, err := asn1.Marshal(policies)
	if err != nil {
		return err
	}
	oid, err := x509.OIDFromASN1OID(policies)
	if err != nil {
		return err
	}
	content, err := oid.MarshalBinary()
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "%v: element % x, content % x\n",
		oid, element, content)
	// end::oid[]

	// tag::bits[]
	flags := asn1.BitString{Bytes: []byte{0b1010_0000}, BitLength: 3}
	fmt.Fprintln(w, "bits:", flags.At(0), flags.At(1), flags.At(2),
		"then", flags.At(3))
	fmt.Fprintf(w, "right aligned: %08b\n", flags.RightAlign())

	full := asn1.BitString{Bytes: []byte{0b1010_0000}, BitLength: 8}
	full.RightAlign()[0] = 0
	fmt.Fprintf(w, "after writing to the result: %08b\n", full.Bytes)
	// end::bits[]
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
